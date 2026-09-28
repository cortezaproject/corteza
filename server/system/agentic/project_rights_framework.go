package agentic

// The built-in "rights" risk framework: the FRIA taxonomies a scenario under
// it picks from, with their English labels.
//
// A COPY of the keys in the webapp's friaTaxonomies.js
// (client/web/unify/src/sections/project/config, project_old/config), labels
// from locale/en/human-webapp/fria.yaml. A key is what a scenario stores, so
// keys are append-only and never renamed; TestRightsFrameworkMatchesWebapp
// fails when this copy and the webapp's disagree.

const rightsFrameworkName = "Fundamental rights (EU Charter)"

type (
	rightsOption struct {
		Key   string
		Label string
	}

	// rightsValue is one fundamental right; Chapter is a rightsChapters key.
	rightsValue struct {
		Key     string
		Chapter string
		Label   string
		Ref     string
	}
)

var rightsChapters = []rightsOption{
	{"dignity", "Dignity"},
	{"freedoms", "Freedoms"},
	{"equality", "Equality"},
	{"solidarity", "Solidarity"},
	{"citizens", "Citizens' Rights"},
	{"justice", "Justice"},
	{"dataPrivacy", "Data & Privacy"},
}

var rightsValues = []rightsValue{
	{"humanDignity", "dignity", "Human Dignity", "Charter Art. 1 · ECHR Preamble"},
	{"rightToLife", "dignity", "Right to Life", "Charter Art. 2 · ECHR Art. 2"},
	{"integrityOfThePerson", "dignity", "Integrity of the Person", "Charter Art. 3"},
	{"prohibitionTortureInhumanTreatment", "dignity", "Prohibition of Torture & Inhuman Treatment", "Charter Art. 4 · ECHR Art. 3"},
	{"prohibitionSlaveryForcedLabour", "dignity", "Prohibition of Slavery & Forced Labour", "Charter Art. 5 · ECHR Art. 4"},
	{"rightToLibertySecurity", "freedoms", "Right to Liberty & Security", "Charter Art. 6 · ECHR Art. 5"},
	{"respectPrivateFamilyLife", "freedoms", "Respect for Private & Family Life", "Charter Art. 7 · ECHR Art. 8"},
	{"freedomThoughtConscienceReligion", "freedoms", "Freedom of Thought, Conscience & Religion", "Charter Art. 10 · ECHR Art. 9"},
	{"freedomExpressionInformation", "freedoms", "Freedom of Expression & Information", "Charter Art. 11 · ECHR Art. 10"},
	{"freedomAssemblyAssociation", "freedoms", "Freedom of Assembly & Association", "Charter Art. 12 · ECHR Art. 11"},
	{"rightToEducation", "freedoms", "Right to Education", "Charter Art. 14"},
	{"freedomChooseOccupation", "freedoms", "Freedom to Choose an Occupation", "Charter Art. 15"},
	{"freedomConductBusiness", "freedoms", "Freedom to Conduct a Business", "Charter Art. 16"},
	{"rightToProperty", "freedoms", "Right to Property", "Charter Art. 17 · ECHR Protocol 1 Art. 1"},
	{"rightToAsylum", "freedoms", "Right to Asylum", "Charter Art. 18"},
	{"equalityBeforeTheLaw", "equality", "Equality Before the Law", "Charter Art. 20"},
	{"nonDiscrimination", "equality", "Non-Discrimination", "Charter Art. 21 · ECHR Art. 14 · Equality Directives"},
	{"culturalReligiousLinguisticDiversity", "equality", "Cultural, Religious & Linguistic Diversity", "Charter Art. 22"},
	{"equalityWomenMen", "equality", "Equality between Women and Men", "Charter Art. 23"},
	{"rightsOfTheChild", "equality", "Rights of the Child", "Charter Art. 24 · UNCRC · DSA Art. 28"},
	{"rightsOfTheElderly", "equality", "Rights of the Elderly", "Charter Art. 25"},
	{"integrationPersonsDisabilities", "equality", "Integration of Persons with Disabilities", "Charter Art. 26 · CRPD"},
	{"workersRightInformation", "solidarity", "Workers' Rights & Right to Information", "Charter Art. 27"},
	{"collectiveBargainingAction", "solidarity", "Right of Collective Bargaining & Action", "Charter Art. 28"},
	{"fairJustWorkingConditions", "solidarity", "Fair & Just Working Conditions", "Charter Art. 31"},
	{"socialSecurityAssistance", "solidarity", "Social Security & Social Assistance", "Charter Art. 34"},
	{"rightToHealthcare", "solidarity", "Right to Healthcare", "Charter Art. 35"},
	{"environmentalProtection", "solidarity", "Environmental Protection", "Charter Art. 37"},
	{"consumerProtection", "solidarity", "Consumer Protection", "Charter Art. 38 · EU Consumer Law"},
	{"rightToVoteStandElection", "citizens", "Right to Vote & Stand for Election", "Charter Art. 39-40 · ECHR Protocol 1 Art. 3"},
	{"rightToGoodAdministration", "citizens", "Right to Good Administration", "Charter Art. 41"},
	{"accessToDocumentsTransparency", "citizens", "Access to Documents & Transparency", "Charter Art. 42 · EU Transparency Reg."},
	{"rightOfPetitionOmbudsman", "citizens", "Right of Petition & Access to the Ombudsman", "Charter Art. 43-44"},
	{"rightToEffectiveRemedyFairTrial", "justice", "Right to an Effective Remedy & Fair Trial", "Charter Art. 47 · ECHR Art. 6"},
	{"presumptionInnocenceRightDefence", "justice", "Presumption of Innocence & Right of Defence", "Charter Art. 48 · ECHR Art. 6(2-3)"},
	{"legalityProportionalityPenalties", "justice", "Legality & Proportionality of Penalties", "Charter Art. 49 · ECHR Art. 7"},
	{"neBisInIdem", "justice", "Right Not to Be Tried Twice (Ne Bis in Idem)", "Charter Art. 50 · ECHR Protocol 7 Art. 4"},
	{"protectionOfPersonalData", "dataPrivacy", "Protection of Personal Data", "Charter Art. 8 · GDPR · AI Act Art. 10"},
	{"rightNotSubjectAutomatedDecisions", "dataPrivacy", "Right Not to Be Subject to Automated Decisions", "GDPR Art. 22 · AI Act Art. 14 & 86"},
	{"rightToExplanation", "dataPrivacy", "Right to Explanation", "GDPR Art. 13-14 · AI Act Art. 86"},
	{"rightsAccessRectificationErasure", "dataPrivacy", "Rights of Access, Rectification & Erasure", "GDPR Art. 15-17"},
}

var rightsTriggers = []rightsOption{
	{"dataQualityIssue", "Data Quality Issue"},
	{"modelDrift", "Model Drift"},
	{"misuseRepurposing", "Misuse / Repurposing"},
	{"automationBias", "Automation Bias"},
	{"edgeCaseOodInput", "Edge Case / OOD Input"},
	{"adversarialInput", "Adversarial Input"},
	{"integrationFailure", "Integration Failure"},
	{"bypassedSafeguard", "Bypassed Safeguard"},
}

var rightsParties = []rightsOption{
	{"jobSeekersApplicants", "Job Seekers / Applicants"},
	{"employeesWorkers", "Employees / Workers"},
	{"customersServiceUsers", "Customers / Service Users"},
	{"citizensGeneralPublic", "Citizens / General Public"},
	{"patientsHealthcareRecipients", "Patients / Healthcare Recipients"},
	{"studentsLearners", "Students / Learners"},
	{"tenantsHousingApplicants", "Tenants / Housing Applicants"},
	{"suspectsAccusedPersons", "Suspects / Accused Persons"},
	{"societyLabourMarket", "Society / Labour Market"},
	{"bystandersThirdParties", "Bystanders / Third Parties"},
	{"competitorsOtherBusinesses", "Competitors / Other Businesses"},
}

var rightsGroups = []rightsOption{
	{"childrenMinors", "Children & Minors"},
	{"olderAdultsElderly", "Older Adults / Elderly"},
	{"personsWithDisabilities", "Persons with Disabilities"},
	{"ethnicRacialMinorities", "Ethnic & Racial Minorities"},
	{"religiousMinorities", "Religious Minorities"},
	{"womenGenderMinorities", "Women & Gender Minorities"},
	{"lgbtqiaPersons", "LGBTQIA+ Persons"},
	{"migrantsAsylumSeekers", "Migrants & Asylum Seekers"},
	{"lowIncomeSocioeconomicDisadvantage", "Low-Income / Socioeconomic Disadvantage"},
	{"neurodivergentPersons", "Neurodivergent Persons"},
	{"languageMinorities", "Language Minorities"},
	{"personsWithMentalHealthConditions", "Persons with Mental Health Conditions"},
	{"unhousedHomelessPersons", "Unhoused / Homeless Persons"},
	{"digitallyExcludedLowLiteracy", "Digitally Excluded / Low Digital Literacy"},
	{"prisonersPersonsInDetention", "Prisoners / Persons in Detention"},
	{"victimsDomesticGenderBasedViolence", "Victims of Domestic / Gender-Based Violence"},
}

var rightsVectors = []rightsOption{
	{"scaleAutomation", "Scale & Automation"},
	{"opacityInexplicability", "Opacity / Inexplicability"},
	{"historicalBiasEncoding", "Historical Bias Encoding"},
	{"misplacedEpistemicAuthority", "Misplaced Epistemic Authority"},
	{"proxyVariableUse", "Proxy Variable Use"},
	{"feedbackLoopSelfFulfillingProphecy", "Feedback Loop / Self-Fulfilling Prophecy"},
	{"automationBiasInOversight", "Automation Bias in Oversight"},
	{"dataAggregationReIdentification", "Data Aggregation / Re-identification"},
	{"systemicEcosystemEffects", "Systemic / Ecosystem Effects"},
	{"lockInDependency", "Lock-in & Dependency"},
}

var rightsBenefitEnablers = []rightsOption{
	{"consistencyAtScale", "Consistency at Scale"},
	{"speedToDecision", "Speed to Decision"},
	{"patternDetection", "Pattern Detection"},
	{"languageLiteracyAccess", "Language & Literacy Access"},
	{"continuousMonitoring", "Continuous Monitoring"},
	{"humanTimeReleased", "Human Time Released"},
	{"personalisedSupport", "Personalised Support"},
	{"costReduction", "Cost Reduction"},
}

var rightsBenefitVectors = []rightsOption{
	{"scaleReach", "Scale & Reach"},
	{"consistencyNonArbitrariness", "Consistency & Non-arbitrariness"},
	{"earlyDetection", "Early Detection"},
	{"accessibility", "Accessibility"},
	{"explanationAid", "Explanation Aid"},
	{"resourceTargeting", "Resource Targeting"},
	{"humanAttentionFreed", "Human Attention Freed"},
	{"continuity", "Continuity"},
}
