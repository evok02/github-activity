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
	client := &http.Client{}
	url := fmt.Sprintf("https://api.github.com/users/%s/events/public", os.Args[1])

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
	for _, v := range events {
		wg.Go(func() {
			fmt.Printf("Type: %s. Repo: %s\n--------------\n", v.Type, v.Repo.Name)
		})
	}
	wg.Wait()
}
