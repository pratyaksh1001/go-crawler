package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
)

func normalizeURL(url string) (string, error) {
	res := strings.Trim(strings.Trim(strings.TrimLeft(strings.TrimLeft(url, "https://"), "http://"), "/"), "#")
	return res, nil
}

func getHeadingFromHTML(html string) string {
	res := ""
	page, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	res = page.Find("main").Find("h1").First().Text()
	if res == "" {
		res = page.Find("h2").First().Text()
	}
	return res
}

func getFirstParagraphFromHTML(html string) string {
	res := ""
	page, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	res = page.Find("main").Find("p").First().Text()
	if res == "" {
		res = page.Find("p").First().Text()
	}
	return res
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	res := []string{}
	page, _ := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	page.Find("a").Each(func(i int, s *goquery.Selection) {
		link, exist := s.Attr("href")
		if exist {
			final, _ := url.JoinPath(link, baseURL.Path)
			res = append(res, final)
		}
	})
	fmt.Println(res)
	return res, nil
}

type PageData struct {
	URL            string   `json:"url"`
	Heading        string   `json:"heading"`
	FirstParagraph string   `json:"first_paragraph"`
	OutgoingLinks  []string `json:"outgoing_links"`
	ImageURLs      []string `json:"image_urls"`
}

func extractPageData(html string, pageURL string) PageData {
	links := []string{}
	imgs := []string{}
	heading := getHeadingFromHTML(html)
	para := getFirstParagraphFromHTML(html)
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		url, _ := s.Attr("href")
		link := pageURL + url
		links = append(links, link)
	})
	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		url, _ := s.Attr("src")
		link := pageURL + url
		imgs = append(imgs, link)
	})
	res := PageData{
		URL:            pageURL,
		Heading:        heading,
		FirstParagraph: para,
		OutgoingLinks:  links,
		ImageURLs:      imgs,
	}
	return res
}

func getHTML(rawURL string) (string, error) {
	client := http.Client{}
	req, err := http.NewRequestWithContext(context.Background(), "GET", rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "pratyaksh_crawler/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	data, err := (io.ReadAll(resp.Body))
	if err != nil {
		return "", err
	}
	return string(data), nil
}

type config struct {
	pages   map[string]int
	baseURL *url.URL
	mu      *sync.Mutex
	wg      *sync.WaitGroup
	c       chan string
	num     int
	output  chan PageData
}

func crawlStarter(arg string, worker int, maxPages int) []PageData {
	m := make(map[string]int)

	baseURL, _ := url.Parse(arg)

	mutex := sync.Mutex{}
	wg := sync.WaitGroup{}
	c := make(chan string, 10000)
	output := make(chan PageData, 10000)
	conf := config{
		pages:   m,
		baseURL: baseURL,
		mu:      &mutex,
		wg:      &wg,
		c:       c,
		num:     0,
		output:  output,
	}

	conf.pages[arg] = 1
	conf.wg.Add(1)
	conf.c <- arg

	for i := 0; i < worker; i++ {
		go conf.crawlPage(arg, maxPages)
	}

	go func() {
		conf.wg.Wait()
		close(conf.c)
		close(conf.output)
		fmt.Println("crawling done 1")
	}()
	res := []PageData{}

	conf.wg.Wait()

	for i := range conf.output {
		res = append(res, i)
	}
	return res
}

func (conf *config) crawlPage(rawBaseURL string, maxPages int) {

	client := http.Client{}

	for rawCurrentURL := range conf.c {
		func() {
			defer conf.wg.Done()
			if !strings.Contains(rawCurrentURL, rawBaseURL) {
				fmt.Println("external link")
				fmt.Println(rawCurrentURL)
				return
			}

			req, err := http.NewRequestWithContext(
				context.Background(),
				"GET",
				rawCurrentURL,
				nil,
			)
			if err != nil {
				return
			}

			req.Header.Set("User-Agent", "pratyaksh_crawler/1.0")

			fmt.Println(rawCurrentURL)
			fmt.Println("crawling......")

			resp, err := client.Do(req)

			if err != nil {
				return
			}
			defer resp.Body.Close()

			data, err := io.ReadAll(resp.Body)
			if err != nil {
				return
			}

			doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(data)))
			if err != nil {
				return
			}
			links := []string{}
			doc.Find("a").Each(func(i int, s *goquery.Selection) {

				link, ok := s.Attr("href")
				if !ok {
					return
				}

				if !strings.HasPrefix(link, "https://") {
					norm, err := normalizeURL(link)
					if err != nil {
						return
					}
					link = rawBaseURL + norm
				}
				links = append(links, link)
				img_urls := []string{}

				doc.Find("img").Each(func(i int, s *goquery.Selection) {
					url, exist := s.Attr("src")
					if exist {
						img_urls = append(img_urls, url)
					}
				})

				crawled_data := PageData{}
				crawled_data.Heading = getHeadingFromHTML(doc.Text())
				crawled_data.FirstParagraph = getFirstParagraphFromHTML(doc.Text())
				crawled_data.URL = rawCurrentURL
				crawled_data.OutgoingLinks = links
				crawled_data.ImageURLs = img_urls

				conf.mu.Lock()
				if conf.num > maxPages {

				} else if _, ok := conf.pages[link]; !ok {
					conf.pages[link] = 1
					conf.wg.Add(1)
					conf.c <- link
					conf.output <- crawled_data
					conf.num += 1
				} else {
					fmt.Println("already crawled")
					fmt.Println(link)
				}
				conf.mu.Unlock()
			})
		}()
	}
}

func writeJSONReport(pages []PageData, filename string) error {
	res := map[string]PageData{}
	for _, page := range pages {
		norm_url, _ := normalizeURL(page.URL)
		res[norm_url] = page
	}
	data, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		fmt.Println("error parsing")
		return err
	}
	os.WriteFile(filename, data, 0644)
	return nil
}
