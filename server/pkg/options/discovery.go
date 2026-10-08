package options

import "os"

func (o *DiscoveryOpt) Cleanup() {
	if o.HumanDomain == "" {
		// The name a Corteza installation sets it under
		o.HumanDomain = os.Getenv("DISCOVERY_CORTEZA_DOMAIN")
	}
}
