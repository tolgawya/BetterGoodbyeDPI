<p align="center">
  <img src="docs/logo.png" width="96" alt="BetterGoodbyeDPI logosu">
</p>

<h1 align="center">BetterGoodbyeDPI</h1>

<p align="center">
  <a href="https://github.com/ValdikSS/GoodbyeDPI">GoodbyeDPI</a> için modern bir Windows uygulaması. <b>Senin</b> hattında çalışan ayarı bulur, servis olarak kurar ve internetin geri kalanını bozmaz.
</p>

<p align="center">
  <a href="README.md">English</a> · <b>Türkçe</b>
</p>

<p align="center">
  <img src="docs/screenshot-tr.png" width="820" alt="BetterGoodbyeDPI ana pencere">
</p>

---

## Neden

GoodbyeDPI iyi çalışıyor ama doğru parametreyi bulmak deneme yanılma işi. Bir operatörde Discord'u açan ayar başka bir operatörde hiçbir işe yaramayabiliyor. Üstüne alakasız siteleri sessizce bozabiliyor: Pinterest CSS'siz açılıyor, Steam mağazası yüklenmiyor. BetterGoodbyeDPI şunları ekliyor:

- **Otomatik test.** 47 ayarı senin bağlantında dener ve şu sırayla dizer: bozulan site yok → Discord çalışıyor → yasaklı siteler açılıyor → hız.
- **Kapsam seçimi.** GoodbyeDPI'ı yalnızca bir listedeki adreslere (varsayılan Discord) ya da tüm bağlantılara uygulayabilirsin.
- **Discord uygulaması için DNS düzeltmesi.** Discord kendi düz DNS sorgularını yapar. Bazı operatörler bunları geciktirdiği için uygulama açılış ekranında takılır. BetterGoodbyeDPI bu sorguları standart dışı portta Quad9 ya da Yandex'e yönlendirebilir.
- **Tek tıkla servis.** Ayar, açılışta başlayan bir Windows servisi olarak kurulur. Eski GoodbyeDPI servisleri temizce kaldırılır.
- **Üç dil.** Türkçe, English ve Русский. Uygulama Windows dilini izler, istediğin an değiştirebilirsin.

## Özellikler

| | |
|---|---|
| **47 yöntem** | TTL, auto-TTL, wrong-seq / wrong-checksum, parçalama ve sahte paket türevleri, ayrıca hazır `-1`…`-9` modları. Kendi parametrelerini yazabileceğin bir alan da var. |
| **İki aşamalı test** | 1. aşama her yöntemi tek denemeyle eler. 2. aşama kalanları 5 denemeyle ölçer, 16 günlük site ve 4 yasaklı siteyi GoodbyeDPI'sız durumla karşılaştırır. |
| **Site kontrolü** | Her site için GoodbyeDPI'sız açılıyor muydu, şimdi açılıyor mu, yan yana gösterir. |
| **Kapsam** | *Sadece liste* · *Liste + gizli SNI* · *Her yerde* |
| **DNS yönlendirme** | Quad9 `9.9.9.9:9953` ya da Yandex `77.88.8.8:1253` (IPv4 + IPv6). Yalnızca kendi düz DNS sorgusunu yapan programları etkiler. Windows'un kendi DoH ayarına dokunmaz. |
| **Temiz kaldırma** | Servisi, WinDivert sürücüsünü ve program verilerini siler. |
| **Açık paket** | GoodbyeDPI ve WinDivert zip'te ayrı dosyalar olarak durur. Uygulama onları SHA-256 ile doğrular ve kurulumda `%ProgramData%\BetterGoodbyeDPI` klasörüne kopyalar. |

## İndirme

`BetterGoodbyeDPI-vX.Y.Z.zip` dosyasını [Releases](../../releases) sayfasından indir ve **tamamını** bir klasöre çıkar. Exe'yi zip'in içinden açma, yanındaki `goodbyedpi` klasörüne ihtiyacı var. Her sürümde bir `SHA256SUMS.txt` dosyası da bulunur.

**Gereksinimler:** Windows 10/11 x64, yönetici izni (WinDivert bir çekirdek sürücüsü yükler) ve [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/). WebView2 Windows 11'de ve çoğu Windows 10'da zaten kurulu.

## Kullanım

1. Çıkardığın klasördeki `BetterGoodbyeDPI.exe`'yi çalıştır, UAC iznini onayla.
2. **Otomatik test**'e bas, 1–3 dakika bekle.
3. En iyi sonuçta **Bu ayarla kur**'a bas.

Bu kadar. Servis Windows ile birlikte başlar. Sonradan yöntemi, kapsamı ya da DNS'i değiştirmek için yeni değerleri seçip **Değişiklikleri uygula**'ya bas.

### Kapsam

| Kapsam | Nelere uygulanır | Ne zaman |
|---|---|---|
| **Sadece liste** | `blacklist.txt` içindeki adresler (varsayılan Discord) | En güvenlisi. Başka hiçbir şeye dokunmaz. |
| **+ Gizli SNI** | Liste + alan adı okunamayan bağlantılar | Yasaklı siteler de çoğu zaman açılır |
| **Her yerde** | Tüm HTTP/HTTPS bağlantıları | Tüm yasaklı siteleri açar. Önce testi çalıştırıp yöntemin hiçbir siteyi bozmadığından emin ol. |

`blacklist.txt` dosyasını düzenlemek için **Site listesi**'ne bas. Düzenleyiciyi kapattığında servis yeniden başlar.

## Nasıl çalışır

BetterGoodbyeDPI bir yöneticidir, GoodbyeDPI'ı **değiştirmez**. Uygulama:

1. GoodbyeDPI **0.2.3rc3** sürümünün orijinal `goodbyedpi.exe` / `WinDivert.dll` / `WinDivert64.sys` (x86_64) dosyalarını `goodbyedpi` klasöründe taşır ve kullanmadan önce SHA-256 değerlerini kontrol eder;
2. testte her aday ayar için GoodbyeDPI'ı geçici bir işlem olarak başlatır ve Discord adreslerini TLS ile dener;
3. kurulumda dosyaları `%ProgramData%\BetterGoodbyeDPI` klasörüne kopyalar ve seçilen parametrelerle `BetterGoodbyeDPI` adlı bir servis kaydeder.

Arayüz WebView2 içinde çizilen HTML'dir ([go-webview2](https://github.com/jchv/go-webview2)). Arka uç Go ile yazıldı.

## Kaynaktan derleme

GoodbyeDPI dosyaları bu depoda tutulmaz. İndirme betiği resmi sürümü indirir ve **her dosyayı sabitlenmiş SHA-256 değeriyle karşılaştırır** (bkz. [`payload/README.md`](payload/README.md)). Değerlerden biri bile tutmazsa derleme durur.

**Windows (PowerShell):**

```powershell
.\build.ps1 -Version v1.0.1
```

**Linux / macOS (çapraz derleme):**

```bash
VERSION=v1.0.1 bash build.sh
```

Go 1.26+ gerekir. Çıktı `dist` klasöründeki zip'tir. İki betik de simge, manifest ve sürüm bilgisini eklemek için [go-winres](https://github.com/tc-hib/go-winres) çalıştırır.

**CI:** her push'ta GitHub Actions exe'yi derler. `v*` ile başlayan bir etiket gönderince zip ve `SHA256SUMS.txt` ile bir Release oluşur:

```bash
git tag v1.0.1 && git push origin v1.0.1
```

## SSS

**Trafiğim şifreleniyor mu? Bu bir VPN mi?**
Hayır. GoodbyeDPI paketlerin nasıl bölünüp gönderildiğini değiştirir, böylece operatörün DPI cihazı alan adını okuyamaz. IP adresin ve rotan aynı kalır. IP adresinden engellenen siteler yine engelli kalır.

**Microsoft Defender ya da başka bir antivirüs dosyayı siliyor.**
Exe imzasız, yönetici olarak çalışıyor, bir servis kuruyor ve ağ sürücüsü kullanıyor. Antivirüsler bu davranışı zararlı yazılıma benzetebiliyor. Geri yüklemeden önce indirdiğin zip'in SHA-256 değerini `SHA256SUMS.txt` ile karşılaştır:

```powershell
Get-FileHash .\BetterGoodbyeDPI-v1.0.1.zip
```

Değer tutmuyorsa dosyayı sil. Tutuyorsa ve bu kaynak koda güveniyorsan programı geri yükleyebilir, dosyayı [Microsoft'a yanlış alarm olarak bildirebilirsin](https://www.microsoft.com/wdsi/filesubmission). Emin değilsen kaynaktan kendin derle. Antivirüsünü kapatma.

**Pencere kapanıyor ama Discord çalışmaya devam ediyor.**
Servis ayrı çalışır. Yalnızca ayar penceresi silinmiş olabilir, antivirüsünün karantinasına bak.

**Akıllı Uygulama Denetimi (Smart App Control) engelliyor.**
Windows 11'in bu ayarı imzasız uygulamaları engeller ve tek bir uygulama için istisna tanımaz. Bu ayar açıkken uygulama çalışmaz.

**Uygulama kendiliğinden kapanıyor.**
`%LOCALAPPDATA%\BetterGoodbyeDPI\crash.log` dosyasına bak. Dosya boşsa uygulamayı büyük ihtimalle antivirüs kapatmıştır. Doluysa içeriğini bir issue'ya ekle.

**Oyunları etkiler mi?**
*Sadece liste* modunda hayır. Her modda GoodbyeDPI yalnızca TCP 80/443 üzerindeki HTTP/HTTPS trafiğiyle, yönlendirme açıksa UDP 53'teki düz DNS ile ilgilenir. Oyun trafiği çoğunlukla başka UDP portlarından gider ve etkilenmez. `-9` modu ayrıca QUIC'i (UDP 443) engeller, tarayıcılar TCP'ye geçer.

**Site listeleri Türkiye'ye göre.**
Testteki uyumluluk ve yasaklı site listeleri Türk operatörlerinde (Türk Telekom, Vodafone) seçildi. Başka ülkeler için pull request'lere açığız.

## Sorumluluk reddi

BetterGoodbyeDPI bağımsız bir projedir. ValdikSS ya da GoodbyeDPI projesiyle **bağlantılı değildir ve onlar tarafından onaylanmamıştır**. GoodbyeDPI ve WinDivert kendi lisanslarıyla, değiştirilmeden dağıtılır. Bulunduğun ülkenin yasalarına uymak senin sorumluluğundadır.

## Lisans

[Apache License 2.0](LICENSE). Üçüncü taraf bileşenler ve lisansları [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) dosyasında.
