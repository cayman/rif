package handlers

import (
	"encoding/xml"
	"net/http"
	"strconv"
	"time"
)

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
	Guid        string `xml:"guid"`
}

type RSSChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []RSSItem `xml:"item"`
}

type RSS struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel RSSChannel `xml:"channel"`
}

func (h *Handler) Feed(w http.ResponseWriter, r *http.Request) {
	terms := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	nodes, err := h.NodeService.GetNodesLast(terms, 5)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rss := RSS{
		Version: "2.0",
		Channel: RSSChannel{
			Title:       "Риф Закиров",
			Link:        "http://rif.name",
			Description: "Авторские страницы Жизненные заметки...",
		},
	}

	for _, node := range nodes {
		item := RSSItem{
			Title:       node.Title,
			Link:        "http://rif.name/node/" + strconv.FormatInt(node.ID, 10),
			Description: node.Desc,
			PubDate:     node.Date.Format(time.RFC1123Z),
			Guid:        "http://rif.name/node/" + strconv.FormatInt(node.ID, 10),
		}
		rss.Channel.Items = append(rss.Channel.Items, item)
	}

	w.Header().Set("Content-Type", "application/xml")
	xml.NewEncoder(w).Encode(rss)
}
