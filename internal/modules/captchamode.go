package modules

import "fmt"

// Rose's /captchamode wording, copied from a live capture (EN-GB).
var captchaModeDescs = map[string]string{
	"button": "Button CAPTCHAs simply require a user to press a button in their welcome message to confirm they're human.",
	"math":   "Math CAPTCHAs require the user to solve a basic maths question. Please note that this may discriminate against users with little maths knowledge.",
	"text":   "Text CAPTCHAs require the user to answer a CAPTCHA containing letters and numbers.",
	"text2":  "Text2 CAPTCHAs are similar to regular text CAPTCHAs, but instead of providing a list of answers, they display a list of characters that the user must select one by one, in the correct order.",
}

func captchaModeDesc(mode string) string { return captchaModeDescs[mode] }

// captchaModeSetReply is the confirmation after /captchamode <mode>.
func captchaModeSetReply(mode string) string {
	return fmt.Sprintf("CAPTCHA set to %s.\n%s", mode, captchaModeDesc(mode))
}
