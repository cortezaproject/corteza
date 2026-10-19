package actionlog

func MakeDebugPolicy() policyMatcher {
	return NewPolicyAll()
}

// MakeProductionPolicy keeps everything above Info, whatever its origin.
func MakeProductionPolicy() policyMatcher {
	return NewPolicyNegate(NewPolicyMatchSeverity(Debug, Info))
}

func MakeDisabledPolicy() policyMatcher {
	return NewPolicyNone()
}
