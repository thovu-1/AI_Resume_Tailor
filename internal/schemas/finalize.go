package schemas

type Verification struct {
	RiskScore int      `json:"risk_score"`
	Issues    []string `json:"issues"`
}
