package reference

type ReferenceType struct {
	RefType     string `json:"refType"`
	Description string `json:"description"`
}
type Reference struct {
	ItemID      int64                  `json:"itemId"`
	RefType     ReferenceType          `json:"refType"`
	ItemCode    string                 `json:"itemCode"`
	Description string                 `json:"description"`
	Metadata    map[string]interface{} `json:"metadata"`
}
