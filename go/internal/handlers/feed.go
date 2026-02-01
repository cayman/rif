package handlers

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"rif/internal/consts/domains"
	"rif/internal/models"
	"rif/internal/web"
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
	// Use common terms list from models
	nodes, err := h.NodeService.GetNodesLast(models.MainPageTerms, 5)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	rss := RSS{
		Version: FeedVersion,
		Channel: RSSChannel{
			Title:       FeedTitle,
			Link:        domains.BaseURL,
			Description: FeedDescription,
		},
	}

	for _, node := range nodes {
		absLink := domains.BaseURL + fmt.Sprintf(web.PathNodeDetail, node.ID)
		item := RSSItem{
			Title:       node.Title,
			Link:        absLink,
			Description: node.Desc,
			PubDate:     node.Date.Format(time.RFC1123Z),
			Guid:        absLink,
		}
		rss.Channel.Items = append(rss.Channel.Items, item)
	}

	w.Header().Set(web.HeaderContentType, web.ContentTypeXML)
	xml.NewEncoder(w).Encode(rss)
}
