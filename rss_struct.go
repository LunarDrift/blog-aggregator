package main

// type RSSFeed struct {
// 	XMLName xml.Name `xml:"rss"`
// 	Text    string   `xml:",chardata"`
// 	Version string   `xml:"version,attr"`
// 	Channel struct {
// 		Text  string `xml:",chardata"`
// 		Title string `xml:"title"`
// 		Link  struct {
// 			Text string `xml:",chardata"`
// 			Href string `xml:"href,attr"`
// 			Rel  string `xml:"rel,attr"`
// 			Type string `xml:"type,attr"`
// 		} `xml:"link"`
// 		Description   string `xml:"description"`
// 		Generator     string `xml:"generator"`
// 		Language      string `xml:"language"`
// 		LastBuildDate string `xml:"lastBuildDate"`
// 		Item          []struct {
// 			Text        string `xml:",chardata"`
// 			Title       string `xml:"title"`
// 			Link        string `xml:"link"`
// 			PubDate     string `xml:"pubDate"`
// 			GUID        string `xml:"guid"`
// 			Description string `xml:"description"`
// 		} `xml:"item"`
// 	} `xml:"channel"`
// }

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}
