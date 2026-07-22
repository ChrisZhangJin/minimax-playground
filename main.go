package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const apiBase = "https://api.minimaxi.com"

var (
	apiKey    string
	apiClient *http.Client
)

func buildClient() *http.Client {
	tr := &http.Transport{}
	if p := os.Getenv("https_proxy"); p != "" {
		if u, err := url.Parse(p); err == nil {
			tr.Proxy = http.ProxyURL(u)
			log.Printf("using proxy for MiniMax API: %s", u.Scheme+"://"+u.Host)
		}
	} else {
		tr.Proxy = http.ProxyFromEnvironment
	}
	return &http.Client{Transport: tr, Timeout: 60 * time.Second}
}

type baseResp struct {
	StatusCode int    `json:"status_code"`
	StatusMsg  string `json:"status_msg"`
}

type createReq struct {
	Model           string `json:"model"`
	Prompt          string `json:"prompt"`
	Duration        int    `json:"duration,omitempty"`
	Resolution      string `json:"resolution,omitempty"`
	PromptOptimizer bool   `json:"prompt_optimizer"`
}

type createResp struct {
	TaskID   string   `json:"task_id"`
	BaseResp baseResp `json:"base_resp"`
}

type queryResp struct {
	TaskID   string   `json:"task_id"`
	Status   string   `json:"status"`
	FileID   string   `json:"file_id"`
	BaseResp baseResp `json:"base_resp"`
}

type retrieveResp struct {
	File struct {
		FileID      int64  `json:"file_id"`
		DownloadURL string `json:"download_url"`
		Filename    string `json:"filename"`
	} `json:"file"`
	BaseResp baseResp `json:"base_resp"`
}

func loadEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k == "key" {
			apiKey = v
		}
	}
	return sc.Err()
}

func apiGet(path string, out any) error {
	req, _ := http.NewRequest(http.MethodGet, apiBase+path, nil)
	req.Header.Set("Authorization", "Bearer "+apiKey)
	resp, err := apiClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return json.Unmarshal(body, out)
}

func apiPost(path string, in, out any) error {
	buf, _ := json.Marshal(in)
	req, _ := http.NewRequest(http.MethodPost, apiBase+path, bytes.NewReader(buf))
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := apiClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return json.Unmarshal(body, out)
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var in struct {
		Prompt     string `json:"prompt"`
		Model      string `json:"model"`
		Resolution string `json:"resolution"`
		Duration   int    `json:"duration"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(in.Prompt) == "" {
		http.Error(w, "prompt is required", http.StatusBadRequest)
		return
	}
	if in.Model == "" {
		in.Model = "MiniMax-Hailuo-02"
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	send := func(event, msg string) {
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, msg)
		flusher.Flush()
	}
	fail := func(msg string) {
		b, _ := json.Marshal(map[string]string{"message": msg})
		send("error", string(b))
	}

	send("status", `{"message":"Submitting generation task..."}`)

	var cr createResp
	err := apiPost("/v1/video_generation", createReq{
		Model:           in.Model,
		Prompt:          in.Prompt,
		Duration:        in.Duration,
		Resolution:      in.Resolution,
		PromptOptimizer: true,
	}, &cr)
	if err != nil {
		fail("request failed: " + err.Error())
		return
	}
	if cr.BaseResp.StatusCode != 0 || cr.TaskID == "" {
		fail(fmt.Sprintf("create failed [%d]: %s", cr.BaseResp.StatusCode, cr.BaseResp.StatusMsg))
		return
	}
	send("status", fmt.Sprintf(`{"message":"Task created (%s). Waiting for generation..."}`, cr.TaskID))

	var fileID string
	deadline := time.Now().Add(15 * time.Minute)
	for time.Now().Before(deadline) {
		time.Sleep(5 * time.Second)
		var qr queryResp
		if err := apiGet("/v1/query/video_generation?task_id="+cr.TaskID, &qr); err != nil {
			send("status", `{"message":"Polling (transient error, retrying)..."}`)
			continue
		}
		switch qr.Status {
		case "Success":
			fileID = qr.FileID
			send("status", `{"message":"Generation complete. Fetching download link..."}`)
		case "Fail":
			fail(fmt.Sprintf("generation failed [%d]: %s", qr.BaseResp.StatusCode, qr.BaseResp.StatusMsg))
			return
		default:
			send("status", fmt.Sprintf(`{"message":"Status: %s..."}`, qr.Status))
		}
		if fileID != "" {
			break
		}
	}
	if fileID == "" {
		fail("timed out waiting for generation")
		return
	}

	var rr retrieveResp
	if err := apiGet("/v1/files/retrieve?file_id="+fileID, &rr); err != nil {
		fail("retrieve failed: " + err.Error())
		return
	}
	if rr.BaseResp.StatusCode != 0 || rr.File.DownloadURL == "" {
		fail(fmt.Sprintf("retrieve failed [%d]: %s", rr.BaseResp.StatusCode, rr.BaseResp.StatusMsg))
		return
	}
	b, _ := json.Marshal(map[string]string{
		"url":      rr.File.DownloadURL,
		"filename": rr.File.Filename,
	})
	send("done", string(b))
}

func main() {
	if k := os.Getenv("KEY"); k != "" {
		apiKey = k
	} else if k := os.Getenv("key"); k != "" {
		apiKey = k
	} else if err := loadEnv(".env"); err != nil {
		log.Fatalf("no KEY env var and cannot read .env: %v", err)
	}
	if apiKey == "" {
		log.Fatal("no API key: set KEY env var or 'key=' in .env")
	}
	apiClient = buildClient()

	http.HandleFunc("/api/generate", generateHandler)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, indexHTML)
	})

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("video-gen server listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
