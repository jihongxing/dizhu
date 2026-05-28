package dto

type CreateTagRequest struct {
	Dimension    string `json:"dimension"`
	TagName      string `json:"tag_name"`
	ArrivalToken string `json:"arrival_token"`
}

type TagActionRequest struct {
	ArrivalToken string `json:"arrival_token"`
	Source       string `json:"source,omitempty"`
	ReasonCode   string `json:"reason_code,omitempty"`
	Note         string `json:"note,omitempty"`
}

type CreateGuideRequest struct {
	GuideText    string `json:"guide_text"`
	ArrivalToken string `json:"arrival_token"`
}

type ChallengeLordRequest struct {
	ArrivalToken string `json:"arrival_token"`
}
