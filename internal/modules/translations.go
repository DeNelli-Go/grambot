package modules

// langStr returns key's string for lang, falling back to English.
func langStr(lang, key string) string {
	if v, ok := trStrings[key][lang]; ok {
		return v
	}
	return trStrings[key]["en"]
}

// Clara's translated user-facing strings. The language keys match what
// translatedLang returns for Rose's /setlang picker codes. Every picker
// language has real strings here; unknown languages fall back to English in
// tr(). Translations are hand-written; placeholders and formatting are kept
// identical across languages.
var trStrings = map[string]map[string]string{
	"welcome_default": {
		"en": "Welcome!", "en-pt": "Ahoy, welcome aboard!", "ml": "സ്വാഗതം!", "hi": "स्वागत है!",
		"ar": "مرحباً!", "az": "Xoş gəldiniz!", "be": "Вітаем!", "bg": "Добре дошли!",
		"ca": "Benvingut!", "de": "Willkommen!", "el": "Καλώς ήρθες!", "es": "¡Bienvenido!",
		"es-ar": "¡Bienvenido!", "es-co": "¡Bienvenido!", "fa": "خوش آمدید!", "fi": "Tervetuloa!",
		"fil": "Maligayang pagdating!", "fr": "Bienvenue !", "he": "ברוך הבא!", "hu": "Üdvözöljük!",
		"id": "Selamat datang!", "it": "Benvenuto!", "ko": "환영합니다!", "ms": "Selamat datang!",
		"nl": "Welkom!", "pl": "Witamy!", "pt": "Bem-vindo!", "pt-br": "Bem-vindo!",
		"ro": "Bine ai venit!", "ru": "Добро пожаловать!", "sr": "Добродошли!", "sr-cs": "Dobrodošli!",
		"ta": "வரவேற்கிறோம்!", "te": "స్వాగతం!", "tr": "Hoş geldiniz!", "uk": "Ласкаво просимо!",
		"uz": "Xush kelibsiz!", "vi": "Chào mừng!", "zh-cn": "欢迎！", "zh-tw": "歡迎！", "cs": "Vítejte!",
	},
	"now_afk": {
		"en": "You are now AFK.", "en-pt": "Ye be AFK now.", "ml": "നിങ്ങൾ ഇപ്പോൾ AFK ആണ്.", "hi": "आप अब AFK हैं.",
		"ar": "أنت الآن غير متواجد (AFK).", "az": "İndi AFK-sınız.", "be": "Вы цяпер AFK.", "bg": "Вече сте AFK.",
		"ca": "Ara estàs AFK.", "de": "Du bist jetzt AFK.", "el": "Είσαι τώρα AFK.", "es": "Ahora estás AFK.",
		"es-ar": "Ahora estás AFK.", "es-co": "Ahora estás AFK.", "fa": "شما اکنون AFK هستید.", "fi": "Olet nyt AFK.",
		"fil": "AFK ka na ngayon.", "fr": "Vous êtes maintenant AFK.", "he": "אתה כעת AFK.", "hu": "Mostantól AFK vagy.",
		"id": "Kamu sekarang AFK.", "it": "Ora sei AFK.", "ko": "지금부터 AFK 상태입니다.", "ms": "Anda kini AFK.",
		"nl": "Je bent nu AFK.", "pl": "Jesteś teraz AFK.", "pt": "Está agora AFK.", "pt-br": "Você está AFK agora.",
		"ro": "Acum ești AFK.", "ru": "Теперь вы AFK.", "sr": "Сада сте AFK.", "sr-cs": "Sada ste AFK.",
		"ta": "நீங்கள் இப்போது AFK ஆக உள்ளீர்கள்.", "te": "మీరు ఇప్పుడు AFK.", "tr": "Artık AFK'sınız.", "uk": "Тепер ви AFK.",
		"uz": "Endi siz AFK.", "vi": "Bạn hiện đang AFK.", "zh-cn": "你现在处于 AFK 状态。", "zh-tw": "你現在處於 AFK 狀態。", "cs": "Nyní jste AFK.",
	},
	"banned": {
		"en": "Banned.", "en-pt": "Banned, ye scallywag!", "ml": "ബാൻ ചെയ്തു.", "hi": "बैन किया.",
		"ar": "تم الحظر.", "az": "Ban edildi.", "be": "Забанены.", "bg": "Баннат.",
		"ca": "Expulsat.", "de": "Gebannt.", "el": "Αποκλείστηκε.", "es": "Baneado.",
		"es-ar": "Baneado.", "es-co": "Baneado.", "fa": "مسدود شد.", "fi": "Estetty.",
		"fil": "Na-ban.", "fr": "Banni.", "he": "נחסם.", "hu": "Kitiltva.",
		"id": "Diblokir.", "it": "Bannato.", "ko": "차단되었습니다.", "ms": "Disekat.",
		"nl": "Verbannen.", "pl": "Zbanowany.", "pt": "Banido.", "pt-br": "Banido.",
		"ro": "Banat.", "ru": "Забанен.", "sr": "Банован.", "sr-cs": "Banovan.",
		"ta": "தடை செய்யப்பட்டார்.", "te": "నిషేధించబడ్డారు.", "tr": "Yasaklandı.", "uk": "Забанено.",
		"uz": "Bloklandi.", "vi": "Đã bị cấm.", "zh-cn": "已被封禁。", "zh-tw": "已被封鎖。", "cs": "Zabanován.",
	},
	// language_set takes one %s: the language code, uppercased as in the picker.
	"language_set": {
		"en": "Language set to %s.", "en-pt": "Tongue set to %s.", "ml": "ഭാഷ %s ആയി മാറ്റി.", "hi": "भाषा %s पर सेट की गई.",
		"ar": "تم تعيين اللغة إلى %s.", "az": "Dil %s olaraq təyin edildi.", "be": "Мову ўстаноўлена на %s.", "bg": "Езикът е зададен на %s.",
		"ca": "Idioma establert a %s.", "de": "Sprache auf %s gesetzt.", "el": "Η γλώσσα ορίστηκε σε %s.", "es": "Idioma establecido en %s.",
		"es-ar": "Idioma configurado en %s.", "es-co": "Idioma configurado en %s.", "fa": "زبان روی %s تنظیم شد.", "fi": "Kieleksi asetettu %s.",
		"fil": "Naka-set ang wika sa %s.", "fr": "Langue définie sur %s.", "he": "השפה הוגדרה ל-%s.", "hu": "A nyelv beállítva: %s.",
		"id": "Bahasa diatur ke %s.", "it": "Lingua impostata su %s.", "ko": "언어가 %s(으)로 설정되었습니다.", "ms": "Bahasa ditetapkan kepada %s.",
		"nl": "Taal ingesteld op %s.", "pl": "Język ustawiony na %s.", "pt": "Idioma definido para %s.", "pt-br": "Idioma definido para %s.",
		"ro": "Limba a fost setată la %s.", "ru": "Язык установлен: %s.", "sr": "Језик постављен на %s.", "sr-cs": "Jezik postavljen na %s.",
		"ta": "மொழி %s ஆக அமைக்கப்பட்டது.", "te": "భాష %s గా సెట్ చేయబడింది.", "tr": "Dil %s olarak ayarlandı.", "uk": "Мову встановлено на %s.",
		"uz": "Til %s ga o‘rnatildi.", "vi": "Ngôn ngữ được đặt thành %s.", "zh-cn": "语言已设置为 %s。", "zh-tw": "語言已設定為 %s。", "cs": "Jazyk nastaven na %s.",
	},
}
