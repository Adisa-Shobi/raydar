package gmail

import "strings"

func (p *Provider) BuildSenderQuery(addresses []string) string {
	if len(addresses) == 0 {
		return ""
	}
	if len(addresses) == 1 {
		return "from:" + addresses[0]
	}
	return "from:(" + strings.Join(addresses, " OR ") + ")"
}
