package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"sync"
	"time"
)

func fetchAndSave(ctx context.Context, cache *sync.Map, client *http.Client, url string, filePath string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted && resp.StatusCode != http.StatusOK {
		return fmt.Errorf("error code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	f, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(body)
	if err != nil {
		return err
	}

	cache.Store(url, body)
	return nil
}

func startWorkers(ctx context.Context, urls []string) {
	var cache = sync.Map{}
	client := http.Client{}
	var wg sync.WaitGroup
	wg.Add(len(urls))
	for i := 0; i < len(urls); i++ {
		go func(cache *sync.Map, client *http.Client, url string) {
			defer wg.Done()
			err := fetchAndSave(ctx, cache, client, url, "/tmp/result_"+path.Base(url))
			if err != nil {
				fmt.Println("did not succeed to fetch the url:", err)
			}
		}(&cache, &client, urls[i])
	}
	wg.Wait()

}
