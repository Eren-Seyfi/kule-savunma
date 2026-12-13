# Kule Savunma derleme komutları. Bütün çıktılar dist/ klasörüne gider.
#
#   make            bu bilgisayar için derle  -> dist/kule-savunma
#   make windows    Windows için derle        -> dist/windows/kule-savunma.exe
#   make linux      Linux için derle          -> dist/linux/kule-savunma
#   make paket      ikisini derleyip paketle  -> dist/*.zip, dist/*.tar.gz
#   make run        derleyip çalıştır (test modu: make run ARGS=-test)
#   make ekran      bütün ekranların görüntüsü -> dist/ekran/<dil>/*.png
#   make test       gofmt, vet ve testler
#   make clean      dist/ klasörünü sil
#
# Ebitengine v2.10 masaüstünde saf Go: CGO_ENABLED=0 ile C derleyicisi
# gerekmez ve Linux programı glibc sürümüne bağlı kalmaz. GitHub Actions
# (.github/workflows/build.yml) da aynı ayarlarla derler.

APP     := kule-savunma
DIST    := dist
LDFLAGS := -s -w
GOBUILD := CGO_ENABLED=0 go build -trimpath

.PHONY: build windows linux paket run ekran test clean

build:
	$(GOBUILD) -ldflags "$(LDFLAGS)" -o $(DIST)/$(APP) .

windows:
	GOOS=windows GOARCH=amd64 $(GOBUILD) -ldflags "$(LDFLAGS) -H=windowsgui" -o $(DIST)/windows/$(APP).exe .

linux:
	GOOS=linux GOARCH=amd64 $(GOBUILD) -ldflags "$(LDFLAGS)" -o $(DIST)/linux/$(APP) .

paket: windows linux
	rm -f $(DIST)/$(APP)-windows-amd64.zip
	cd $(DIST)/windows && zip -q ../$(APP)-windows-amd64.zip $(APP).exe
	tar -C $(DIST)/linux -czf $(DIST)/$(APP)-linux-amd64.tar.gz $(APP)
	@ls -lh $(DIST)/*.zip $(DIST)/*.tar.gz

run: build
	./$(DIST)/$(APP) $(ARGS)

ekran: build
	rm -rf $(DIST)/ekran
	./$(DIST)/$(APP) -screenshot $(DIST)/ekran

test:
	@test -z "$$(gofmt -l .)" || { echo "gofmt uygulanmamış dosyalar:"; gofmt -l .; exit 1; }
	go vet ./...
	go test ./...

clean:
	rm -rf $(DIST)
