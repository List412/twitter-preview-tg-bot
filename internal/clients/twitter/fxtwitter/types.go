package fxtwitter

// Response is the payload of https://api.fxtwitter.com/2/status/{id}
type Response struct {
	Code    int     `json:"code"`
	Message string  `json:"message"`
	Status  *Status `json:"status"`
	Author  *Author `json:"author"`
}

type Status struct {
	ID            string         `json:"id"`
	URL           string         `json:"url"`
	Text          string         `json:"text"`
	Author        Author         `json:"author"`
	Replies       int            `json:"replies"`
	Reposts       int            `json:"reposts"`
	Likes         int            `json:"likes"`
	Quotes        int            `json:"quotes"`
	Views         *int64         `json:"views"`
	CreatedAt     string         `json:"created_at"`
	Media         Media          `json:"media"`
	CommunityNote *CommunityNote `json:"community_note"`
}

type Author struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ScreenName string `json:"screen_name"`
}

type CommunityNote struct {
	Text string `json:"text"`
}

type Media struct {
	Photos []Photo `json:"photos"`
	Videos []Video `json:"videos"`
}

type Photo struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	URL  string `json:"url"`
}

type Video struct {
	ID       string   `json:"id"`
	Type     string   `json:"type"`
	URL      string   `json:"url"`
	Duration float64  `json:"duration"`
	Formats  []Format `json:"formats"`
}

type Format struct {
	URL       string `json:"url"`
	Container string `json:"container"`
	Codec     string `json:"codec"`
	Bitrate   int64  `json:"bitrate"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}
