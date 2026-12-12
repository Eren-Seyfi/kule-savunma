package sound

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Aynı efekt bu kadar tickten (1/60 sn) sık çalınmaz: on okçu aynı anda
// ateş edince on kat yüksek bir "pat" yerine tek bir ses duyulur.
const minGapTicks = 4

// Aynı anda en çok bu kadar efekt çalar; fazlası sessizce atlanır.
const maxVoices = 16

// Bank, üretilmiş bütün sesleri tutar ve çalar. Sıfır değeri (ya da nil)
// sessizdir: testler ve ses kartı olmayan makineler için.
type Bank struct {
	ctx     *audio.Context
	effects [idCount][]byte // hazır PCM (float32, stereo)
	next    [idCount]int    // efektin yeniden çalınabileceği en erken tick
	tick    int
	voices  []*audio.Player
	music   *audio.Player

	master, musicVol, sfxVol float64
}

// NewBank, bütün efektleri ve şarkıyı üretir. Şarkının üretimi biraz
// sürer (~0.2 sn); oyun açılırken bir kez yapılır.
func NewBank(ctx *audio.Context) *Bank {
	b := &Bank{ctx: ctx, master: 1, musicVol: 1, sfxVol: 1}
	for id := range idCount {
		mono := generate(id)
		b.effects[id] = encodeStereo(mono, mono)
	}
	l, r := Song()
	pcm := encodeStereo(l, r)
	loop := audio.NewInfiniteLoopF32(bytes.NewReader(pcm), int64(len(pcm)))
	if p, err := ctx.NewPlayerF32(loop); err == nil {
		b.music = p
	}
	b.applyMusicVolume()
	return b
}

// encodeStereo, iki kanalı ebiten'in beklediği biçime çevirir: küçük
// sonlu (little-endian) float32, sol-sağ dönüşümlü.
func encodeStereo(l, r buffer) []byte {
	out := make([]byte, len(l)*8)
	for i := range l {
		binary.LittleEndian.PutUint32(out[i*8:], math.Float32bits(l[i]))
		binary.LittleEndian.PutUint32(out[i*8+4:], math.Float32bits(r[i]))
	}
	return out
}

// SetVolumes, ses düzeylerini ayarlar (0..1). Etkin ses = genel × tür.
func (b *Bank) SetVolumes(master, music, sfx float64) {
	if b == nil {
		return
	}
	b.master, b.musicVol, b.sfxVol = master, music, sfx
	b.applyMusicVolume()
}

func (b *Bank) applyMusicVolume() {
	if b.music != nil {
		b.music.SetVolume(b.master * b.musicVol)
	}
}

// PlayMusic, şarkıyı başlatır (zaten çalıyorsa bir şey yapmaz).
func (b *Bank) PlayMusic() {
	if b != nil && b.music != nil && !b.music.IsPlaying() {
		b.music.Play()
	}
}

// Update, her tick bir kez çağrılır: zamanı ilerletir ve biten
// efektlerin çalarlarını bırakır.
func (b *Bank) Update() {
	if b == nil {
		return
	}
	b.tick++
	live := b.voices[:0]
	for _, p := range b.voices {
		if p.IsPlaying() {
			live = append(live, p)
		}
	}
	clear(b.voices[len(live):]) // bırakılan çalarlar çöp toplayıcıya gitsin
	b.voices = live
}

// Play, efekti çalar. Ses kapalıysa, efekt az önce çalındıysa ya da
// aynı anda çok fazla ses varsa sessizce atlar.
func (b *Bank) Play(id ID) {
	if b == nil || b.ctx == nil || id < 0 || id >= idCount {
		return
	}
	vol := b.master * b.sfxVol
	if vol <= 0 || len(b.voices) >= maxVoices {
		return
	}
	if b.tick < b.next[id] {
		return
	}
	b.next[id] = b.tick + minGapTicks
	p := b.ctx.NewPlayerF32FromBytes(b.effects[id])
	p.SetVolume(vol)
	p.Play()
	b.voices = append(b.voices, p)
}
