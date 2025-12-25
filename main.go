package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	//"time"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("not enough arguments... \n try github-activity <username>")
	}
	username := os.Args[1]

	client := &http.Client{}
	url := fmt.Sprintf("https://api.github.com/users/%s/events/public", username)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Fatal("could't create the request")
	}

	req.Header.Add("Accept", "application/vnd.github+json")
	req.Header.Add("X-GitHub-Api-Version", "2022-11-28")
	resp, err := client.Do(req)
	if err != nil {
		log.Fatal("couldn't handle the respons")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatal("couldn't get body info")
	}

	var events []GitHubActivity
	err = json.Unmarshal(body, &events)
	if err != nil {
		log.Fatal("could't make unmarshal")
	}

	wg := new(sync.WaitGroup)
	mu := new(sync.Mutex)

	st := make(stats)
	for _, v := range events {
		wg.Go(func() {
			switch Event(v.Type) {
			case PushEvent:
				mu.Lock()
				if _, ok := st[v.Repo.Name]; !ok {
					st[v.Repo.Name] = NewRepo()
					st[v.Repo.Name].num[PushEvent]++
				} else {
					st[v.Repo.Name].num[PushEvent]++
				}
				mu.Unlock()

			case WatchEvent:
				mu.Lock()
				if _, ok := st[v.Repo.Name]; !ok {
					st[v.Repo.Name] = NewRepo()
					st[v.Repo.Name].num[WatchEvent]++
				} else {
					st[v.Repo.Name].num[WatchEvent]++
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()

	for k, v := range st {
		for k1, v1 := range v.num {
			fmt.Printf("- Made %d %s in %s\n", v1, k1, k)
		}
	}
}
