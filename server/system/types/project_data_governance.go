package types

import "encoding/json"

// The answers a yes/no question of Data Governance may hold; empty is "not
// recorded yet".
var ProjectDataGovernanceAnswers = []string{"", "yes", "no"}

// ParseProjectDataGovernance reads the Data Governance answers a request
// carries as JSON.
func ParseProjectDataGovernance(ss []string) (p *ProjectDataGovernance, err error) {
	p = &ProjectDataGovernance{}
	if len(ss) == 0 {
		return
	}
	return p, json.Unmarshal([]byte(ss[0]), p)
}
