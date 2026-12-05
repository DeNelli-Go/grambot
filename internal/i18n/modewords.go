package i18n

// modeWords holds the punishment words that replies insert into translated
// sentences ("Users that flood will be banned."), for languages where the
// machine translated catalog has no entry for them.
var modeWords = map[string]map[string]string{
	"zh-cn": {"banned": "已封禁", "muted": "已禁言", "kicked": "已踢出"},
	"zh-tw": {"banned": "已封鎖", "muted": "已禁言", "kicked": "已踢出"},
	"cs":    {"banned": "zabanován", "muted": "umlčen", "kicked": "vyhozen"},
	"de":    {"banned": "gebannt", "muted": "stumm geschaltet", "kicked": "gekickt"},
	"hi":    {"banned": "प्रतिबंधित", "muted": "म्यूट", "kicked": "निकाल दिया गया"},
}
