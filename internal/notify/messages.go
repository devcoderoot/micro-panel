package notify

import "fmt"

// The messages sent to Telegram, in English. They are kept here and not in the catalogs of the web interface,
// because the mcp-notify service has no web interface.
var messages = map[string]map[string]string{
	"en": {
		"test":         "✅ Micro Panel on <b>%s</b> can send you alerts.",
		"start.ok":     "This chat will get the alerts of Micro Panel. Finish on the Telegram page of the panel.",
		"start.no":     "This bot belongs to a Micro Panel and answers only the chat its owner chose.",
		"cpu":          "CPU %.0f%% for %d minutes",
		"mem":          "memory %.0f%% for %d minutes",
		"disk":         "disk %s is %.0f%% full",
		"service":      "%s has stopped (%s)",
		"site":         "website %s does not answer (%s)",
		"cert":         "the certificate of %s ends in %d days",
		"problem":      "🔴 <b>%s</b>: %s",
		"again":        "🔴 <b>%s</b>, still: %s",
		"solved":       "🟢 <b>%s</b>: solved, %s",
		"lost":         "🔴 <b>%s</b> has not reported for %d minutes. The machine may be down or cut off.",
		"back":         "🟢 <b>%s</b> reports again.",
		"hub.lost":     "🔴 <b>%s</b> cannot reach the hub (%s) for %d minutes: the hub may be down. This machine sends its own alerts until the hub answers.",
		"hub.back":     "🟢 <b>%s</b> reaches the hub again.",
		"login.new":    "🔑 <b>%s</b>: sign-in to the panel from a new address %s",
		"login.fails":  "⚠️ <b>%s</b>: %d failed sign-ins in 10 minutes, the last from %s",
		"banned":       "🚫 <b>%s</b>: fail2ban banned %s (%s)",
		"backup.ok":    "💾 <b>%s</b>: backup of %s done",
		"backup.fail":  "❌ <b>%s</b>: backup of %s failed: %s",
		"renew.fail":   "❌ <b>%s</b>: renewing the certificates failed: %s",
		"release":      "🆕 Micro Panel %s is out; <b>%s</b> runs %s.",
		"danger":       "⚠️ <b>%s</b>: %s %s by %s",
		"danger.fail":  "⚠️ <b>%s</b>: %s %s by %s (failed)",
		"status.title": "<b>Micro Panel</b> %d machines",
		"status.line":  "%s <b>%s</b> CPU %.0f%% · RAM %.0f%% · disk %.0f%% · up %s",
		"status.lost":  "🔴 <b>%s</b> silent for %s",
		"status.alert": "    ↳ %s",
		"help":         "/status: the state of every machine",
	},
}

// Msg is a message in a language, English when the language or the key is missing. Every argument that is text from outside (a
// name, an address, an error) must be passed through Escape first.
func Msg(lang, key string, args ...any) string {
	m, ok := messages[lang][key]
	if !ok {
		m = messages["en"][key]
	}
	return fmt.Sprintf(m, args...)
}
