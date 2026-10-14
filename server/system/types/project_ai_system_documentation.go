package types

import "encoding/json"

// ParseProjectAiSystemOversight reads the Art. 14 answers a request carries
// as JSON.
func ParseProjectAiSystemOversight(ss []string) (p *ProjectAiSystemOversight, err error) {
	p = &ProjectAiSystemOversight{}
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), p)
}

// ParseProjectAiSystemTransparency reads the Art. 13 and Art. 50 answers a
// request carries as JSON.
func ParseProjectAiSystemTransparency(ss []string) (p *ProjectAiSystemTransparency, err error) {
	p = &ProjectAiSystemTransparency{}
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), p)
}
