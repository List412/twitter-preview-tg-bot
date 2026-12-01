package tikwm

type Response struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data *Video `json:"data"`
}

type Video struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Play         string   `json:"play"`
	WMPlay       string   `json:"wmplay"`
	HDPlay       string   `json:"hdplay"`
	Music        string   `json:"music"`
	Cover        string   `json:"cover"`
	Duration     int      `json:"duration"`
	Size         int64    `json:"size"`
	HDSize       int64    `json:"hd_size"`
	WMSize       int64    `json:"wm_size"`
	PlayCount    int      `json:"play_count"`
	DiggCount    int      `json:"digg_count"`
	CommentCount int      `json:"comment_count"`
	ShareCount   int      `json:"share_count"`
	CollectCount int      `json:"collect_count"`
	CreateTime   int64    `json:"create_time"`
	Images       []string `json:"images"`
	Author       Author   `json:"author"`
}

type Author struct {
	ID       string `json:"id"`
	UniqueID string `json:"unique_id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}
