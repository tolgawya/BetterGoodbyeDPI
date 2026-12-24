//go:build windows

package main

import (
	"fmt"
	"sync"

	"golang.org/x/sys/windows"
)

// Supported UI languages. The web UI has its own (larger) dictionary in ui/index.html;
// this one only covers messages produced by the backend.
var langs = []string{"tr", "en", "ru"}

var (
	langMu  sync.RWMutex
	curLang = detectLang()
)

// detectLang picks the initial language from the Windows display language.
func detectLang() string {
	id := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage")
	if id.Find() != nil {
		return "en"
	}
	r, _, _ := id.Call()
	switch r & 0x3ff { // primary language id
	case 0x1f:
		return "tr"
	case 0x19:
		return "ru"
	}
	return "en"
}

func setLang(l string) {
	for _, x := range langs {
		if x == l {
			langMu.Lock()
			curLang = l
			langMu.Unlock()
		}
	}
}

func getLang() string {
	langMu.RLock()
	defer langMu.RUnlock()
	return curLang
}

// T returns the backend message for key in the current language.
func T(key string, a ...any) string {
	m, ok := msgs[key]
	if !ok {
		return key
	}
	s := m[getLang()]
	if s == "" {
		s = m["en"]
	}
	if len(a) > 0 {
		return fmt.Sprintf(s, a...)
	}
	return s
}

var msgs = map[string]map[string]string{
	"err_mgr":    {"tr": "servis yöneticisine bağlanılamadı: %v", "en": "could not connect to the service manager: %v", "ru": "не удалось подключиться к диспетчеру служб: %v"},
	"err_stop":   {"tr": "%s servisi durdurulamadı", "en": "could not stop the %s service", "ru": "не удалось остановить службу %s"},
	"err_noinst": {"tr": "servis kurulu değil", "en": "the service is not installed", "ru": "служба не установлена"},
	"err_start":  {"tr": "servis başlatılamadı: %v", "en": "could not start the service: %v", "ru": "не удалось запустить службу: %v"},
	"err_norun":  {"tr": "servis başlatıldı ama çalışır duruma geçmedi", "en": "the service was started but never reached the running state", "ru": "служба запущена, но не перешла в рабочее состояние"},
	"err_delete": {"tr": "eski servis silinemedi: %v", "en": "could not remove the old service: %v", "ru": "не удалось удалить старую службу: %v"},
	"err_create": {"tr": "servis oluşturulamadı (birkaç saniye sonra tekrar dene): %v", "en": "could not create the service (try again in a few seconds): %v", "ru": "не удалось создать службу (повторите через несколько секунд): %v"},
	"err_write":  {"tr": "%s yazılamadı: %v", "en": "could not write %s: %v", "ru": "не удалось записать %s: %v"},
	"err_missing": {
		"tr": "%s bulunamadı. Zip'i tamamen çıkar ve exe'yi o klasörden aç (aranan klasör: %s). Dosya sonradan kaybolduysa antivirüsünün karantinasına bak.",
		"en": "%s was not found. Extract the whole zip and run the exe from that folder (looked in: %s). If the file disappeared later, check your antivirus quarantine.",
		"ru": "Файл %s не найден. Распакуйте весь zip и запустите exe из этой папки (искали в: %s). Если файл пропал позже, проверьте карантин антивируса."},
	"err_changed": {
		"tr": "%s orijinal GoodbyeDPI dosyasıyla aynı değil, bu yüzden kullanılmadı. Zip'i Releases sayfasından yeniden indir.",
		"en": "%s does not match the original GoodbyeDPI file, so it was not used. Download the zip again from the Releases page.",
		"ru": "Файл %s не совпадает с оригиналом GoodbyeDPI и не был использован. Скачайте zip заново со страницы Releases."},
	"err_notrun":    {"tr": "servis çalışmıyor; önce kur veya başlat", "en": "the service is not running; install or start it first", "ru": "служба не запущена; сначала установите или запустите её"},
	"err_busy":      {"tr": "Başka bir işlem sürüyor, bitmesini bekle.", "en": "Another operation is in progress, please wait.", "ru": "Выполняется другая операция, подождите."},
	"err_emptymode": {"tr": "Yöntem boş olamaz.", "en": "The method cannot be empty.", "ru": "Метод не может быть пустым."},
	"err_restart":   {"tr": "test bitti ama servis yeniden başlatılamadı: %v", "en": "the test finished but the service could not be restarted: %v", "ru": "тест завершён, но службу не удалось перезапустить: %v"},
	"err_panic":     {"tr": "beklenmeyen hata: %v", "en": "unexpected error: %v", "ru": "непредвиденная ошибка: %v"},
	"err_webview": {
		"tr": "Pencere açılamadı. Microsoft Edge WebView2 Runtime gerekli.\n\nWindows 11'de normalde yüklüdür; yoksa Microsoft'un sitesinden \"WebView2 Runtime\" kurulabilir.",
		"en": "The window could not be opened. Microsoft Edge WebView2 Runtime is required.\n\nIt ships with Windows 11; otherwise install \"WebView2 Runtime\" from Microsoft's website.",
		"ru": "Не удалось открыть окно. Требуется Microsoft Edge WebView2 Runtime.\n\nВ Windows 11 он установлен по умолчанию; иначе установите \"WebView2 Runtime\" с сайта Microsoft."},
	"svc_desc": {"tr": "GoodbyeDPI'ı seçilen kapsamda çalıştırır (BetterGoodbyeDPI)", "en": "Runs GoodbyeDPI with the selected scope (BetterGoodbyeDPI)", "ru": "Запускает GoodbyeDPI в выбранном режиме (BetterGoodbyeDPI)"},

	"op_install": {"tr": "Kuruluyor", "en": "Installing", "ru": "Установка"},
	"op_start":   {"tr": "Başlatılıyor", "en": "Starting", "ru": "Запуск"},
	"op_stop":    {"tr": "Durduruluyor", "en": "Stopping", "ru": "Остановка"},
	"op_remove":  {"tr": "Kaldırılıyor", "en": "Removing", "ru": "Удаление"},
	"op_list":    {"tr": "Site listesi açık", "en": "Site list is open", "ru": "Список сайтов открыт"},
	"op_sites":   {"tr": "Siteler kontrol ediliyor", "en": "Checking sites", "ru": "Проверка сайтов"},
	"op_test":    {"tr": "Otomatik test", "en": "Auto test", "ru": "Автотест"},

	"msg_installed":   {"tr": "Kuruldu ve başlatıldı: %s", "en": "Installed and started: %s", "ru": "Установлено и запущено: %s"},
	"msg_started":     {"tr": "Servis başlatıldı", "en": "Service started", "ru": "Служба запущена"},
	"msg_stopped":     {"tr": "Servis durduruldu", "en": "Service stopped", "ru": "Служба остановлена"},
	"msg_removed":     {"tr": "BetterGoodbyeDPI kaldırıldı", "en": "BetterGoodbyeDPI removed", "ru": "BetterGoodbyeDPI удалён"},
	"msg_listrestart": {"tr": "Liste kaydedildi, servis yeniden başlatıldı", "en": "List saved, service restarted", "ru": "Список сохранён, служба перезапущена"},
	"msg_list":        {"tr": "Liste kaydedildi", "en": "List saved", "ru": "Список сохранён"},
	"msg_sites":       {"tr": "Site kontrolü tamamlandı", "en": "Site check complete", "ru": "Проверка сайтов завершена"},
	"msg_test":        {"tr": "Test tamamlandı", "en": "Test complete", "ru": "Тест завершён"},
	"msg_testbest":    {"tr": " · en iyi: %s", "en": " · best: %s", "ru": " · лучший: %s"},

	"ph_prep":  {"tr": "Hazırlanıyor", "en": "Preparing", "ru": "Подготовка"},
	"ph_base":  {"tr": "GoodbyeDPI kapalıyken ölçülüyor", "en": "Measuring without GoodbyeDPI", "ru": "Замер без GoodbyeDPI"},
	"site_off": {"tr": "GoodbyeDPI kısa süre kapatılıp siteler deneniyor", "en": "Briefly stopping GoodbyeDPI and testing sites", "ru": "GoodbyeDPI ненадолго остановлен, проверяем сайты"},
	"site_on":  {"tr": "GoodbyeDPI açıkken siteler deneniyor", "en": "Testing sites with GoodbyeDPI on", "ru": "Проверяем сайты с включённым GoodbyeDPI"},
	"note_dns": {"tr": "DNS yönlendirme açıkken de Discord'un adresi yanlış çözülüyor. DNS hedefini değiştir.", "en": "Discord still resolves to a wrong address with DNS redirection on. Try another DNS target.", "ru": "Даже с перенаправлением DNS адрес Discord определяется неверно. Смените DNS-сервер."},

	"log_install": {"tr": "Kurulum: %s  kapsam=%d  dns=%v/%d", "en": "Install: %s  scope=%d  dns=%v/%d", "ru": "Установка: %s  режим=%d  dns=%v/%d"},
	"log_dns":     {"tr": "DNS (GoodbyeDPI kapalı): %s %v", "en": "DNS (GoodbyeDPI off): %s %v", "ru": "DNS (GoodbyeDPI выкл.): %s %v"},
	"log_disc":    {"tr": "Discord (GoodbyeDPI kapalı): %s", "en": "Discord (GoodbyeDPI off): %s", "ru": "Discord (GoodbyeDPI выкл.): %s"},
	"log_sites":   {"tr": "Normal siteler: %d/%d açılıyor; engelli: %v", "en": "Regular sites: %d/%d reachable; blocked: %v", "ru": "Обычные сайты: %d/%d доступны; заблокированы: %v"},
	"log_s1":      {"tr": "1. aşama: %d ayar eleniyor", "en": "Stage 1: screening %d settings", "ru": "Этап 1: отбор %d настроек"},
	"log_s2":      {"tr": "2. aşama: %d ayar ölçülüyor", "en": "Stage 2: measuring %d settings", "ru": "Этап 2: замер %d настроек"},
	"log_invalid": {"tr": "geçersiz parametre", "en": "invalid parameters", "ru": "неверные параметры"},
	"log_best":    {"tr": "EN İYİ: %s", "en": "BEST: %s", "ru": "ЛУЧШИЙ: %s"},
	"ok":          {"tr": "doğru", "en": "correct", "ru": "верно"},
	"wrong":       {"tr": "YANLIŞ", "en": "WRONG", "ru": "НЕВЕРНО"},
	"blocked":     {"tr": "ENGELLİ", "en": "BLOCKED", "ru": "ЗАБЛОКИРОВАН"},
	"open":        {"tr": "AÇIK", "en": "OPEN", "ru": "ДОСТУПЕН"},
	"migrated":    {"tr": "Eski DiscordDPI kurulumu BetterGoodbyeDPI'a taşındı", "en": "Migrated the old DiscordDPI install to BetterGoodbyeDPI", "ru": "Старая установка DiscordDPI перенесена в BetterGoodbyeDPI"},
}
