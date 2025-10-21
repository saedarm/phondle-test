package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type MWResponse struct {
	Hwi struct {
		Prs []struct {
			Mw    string `json:"mw"`
			Sound struct {
				Audio string `json:"audio"`
			} `json:"sound"`
		} `json:"prs"`
	} `json:"hwi"`
}

func FetchPronunciationAudio(word string) ([]byte, error) {
	apiKey := os.Getenv("MW_API_KEY")
	url := fmt.Sprintf("https://www.dictionaryapi.com/api/v3/references/collegiate/json/%s?key=%s", word, apiKey)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var mw []MWResponse
	if err := json.Unmarshal(data, &mw); err != nil {
		return nil, err
	}

	if len(mw) == 0 || len(mw[0].Hwi.Prs) == 0 {
		return nil, fmt.Errorf("no pronunciation available")
	}

	audioFile := mw[0].Hwi.Prs[0].Sound.Audio
	subdir := string(audioFile[0])
	if audioFile[:3] == "bix" {
		subdir = "bix"
	} else if audioFile[:2] == "gg" {
		subdir = "gg"
	} else if audioFile[0] >= '0' && audioFile[0] <= '9' {
		subdir = "number"
	}

	audioURL := fmt.Sprintf("https://media.merriam-webster.com/audio/prons/en/us/mp3/%s/%s.mp3", subdir, audioFile)

	audioResp, err := http.Get(audioURL)
	if err != nil {
		return nil, err
	}
	defer audioResp.Body.Close()
	return io.ReadAll(audioResp.Body)
}
