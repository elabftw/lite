/*
 * This file is part of eLabFTW Desktop.
 *
 * @author Nicolas CARPi / Deltablot
 * @author Moustapha Camara / Deltablot
 * @copyright 2026 Nicolas CARPi
 * @see https://www.elabftw.net Official website
 * SPDX-License-Identifier: GPL-3.0-or-later
 */
package main

import (
	"bytes"
	"crypto/tls"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type elabftwClientConfig struct {
	InstanceID int64
	SiteURL    string
	APIKey     string
	VerifyTLS  bool
}

type ElabftwInfo struct {
	Raw map[string]any `json:"raw"`
}

type elabftwErrorResponse struct {
	Code        int    `json:"code"`
	Message     string `json:"message"`
	Description string `json:"description"`
}

func (a *App) loadElabftwClientConfig(profileUUID string, instanceID int64) (*elabftwClientConfig, error) {
	profileUUID, err := a.requireUnlockedProfile(profileUUID)
	if err != nil {
		return nil, err
	}
	if instanceID <= 0 {
		return nil, fmt.Errorf("Invalid instance id")
	}

	pdir, err := profileDir(profileUUID)
	if err != nil {
		return nil, err
	}

	db, err := OpenProfileDB(pdir)
	if err != nil {
		return nil, fmt.Errorf("open profile db: %w", err)
	}
	defer db.Close()

	var cfg elabftwClientConfig
	var encryptedAPIKey string

	err = db.QueryRow(`
		SELECT id, site_url, api_key, verify_tls
		FROM elabftw_instances
		WHERE id = ?
	`, instanceID).Scan(
		&cfg.InstanceID,
		&cfg.SiteURL,
		&encryptedAPIKey,
		&cfg.VerifyTLS,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("eLabFTW instance not found")
	}
	if err != nil {
		return nil, fmt.Errorf("query elabftw instance: %w", err)
	}

	apiKey, err := decryptString(a.activeKey, encryptedAPIKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt api key: %w", err)
	}

	cfg.SiteURL = normalizeElabftwSiteURL(cfg.SiteURL)
	cfg.APIKey = strings.TrimSpace(apiKey)

	if err := validateInstanceURL(cfg.SiteURL); err != nil {
		return nil, err
	}
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("eLabFTW API key is empty")
	}

	return &cfg, nil
}

func validateInstanceURL(siteURL string) error {
	if siteURL == "" {
		return errors.New("Site URL is empty")
	}
	if requireVerifiedHTTPS {
		u, err := url.Parse(siteURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
			return errors.New("Enter an HTTPS instance URL without embedded credentials")
		}
	}
	return nil
}

func proxySettings(*http.Request) (*url.URL, error) {
	proxy_address := os.Getenv("http_proxy")
	if proxy_address != "" {
		return url.Parse(proxy_address)
	} else {
		return nil, nil
	}
}

func elabftwHTTPClient(verifyTLS bool, longTimeout bool) *http.Client {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			// Ignore disabled verification stored by earlier versions.
			InsecureSkipVerify: !requireVerifiedHTTPS && !verifyTLS,
		},
		Proxy: proxySettings,
	}

	// regular API requests should fail quickly if the server is unreachable
	// but Uploads get a much longer timeout because the deadline covers the entire
	// request, including sending the file, which may take several minutes on
	// slower connections
	timeout := 30 * time.Second // 30 sec
	if longTimeout {
		timeout = 10 * time.Minute // 10 mins
	}
	client := &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}
	if requireVerifiedHTTPS {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			// Keep API keys and replayable upload bodies on the configured origin.
			if req.URL.Scheme != "https" || !strings.EqualFold(req.URL.Host, via[0].URL.Host) || req.URL.User != nil {
				return errors.New("refusing redirect outside the configured HTTPS instance")
			}
			if len(via) >= 10 {
				return errors.New("stopped after 10 redirects")
			}
			return nil
		}
	}
	return client
}

func (a *App) elabftwRequest(
	profileUUID string,
	instanceID int64,
	method string,
	path string,
	body io.Reader,
	isUpload bool,
	headers ...map[string]string,
) (*http.Response, error) {
	cfg, err := a.loadElabftwClientConfig(profileUUID, instanceID)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(method, elabftwAPIBaseURL(cfg.SiteURL)+path, body)
	if err != nil {
		return nil, fmt.Errorf("create elabftw request: %w", err)
	}

	req.Header.Set("Authorization", cfg.APIKey)
	req.Header.Set("Accept", "application/json")

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	for _, h := range headers {
		for k, v := range h {
			req.Header.Set(k, v)
		}
	}

	client := elabftwHTTPClient(cfg.VerifyTLS, isUpload)

	// Uncomment the logging below when debugging API requests locally.
	// log.Printf("API REQUEST: %s %s", method, req.URL.RequestURI())

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("API ERROR: %v", err)
		return nil, fmt.Errorf("call elabftw %s %s: %w", method, path, err)
	}

	// log.Printf("API RESPONSE: %s %s -> %d", method, path, resp.StatusCode)

	// Uncomment this block to log response bodies as well.
	// It reads the entire response into memory, including file downloads.
	/*
		responseBody, err := io.ReadAll(resp.Body)
		if err != nil {
			resp.Body.Close()
			return nil, err
		}
		resp.Body.Close()

		log.Printf("API RESPONSE BODY: %s", string(responseBody))

		// Restore the body so the rest of the app can still read it
		resp.Body = io.NopCloser(bytes.NewReader(responseBody))
	*/

	return resp, nil
}

// http.Response is an open stream, so we need to close it when done reading
func closeResponseBody(resp *http.Response) {
	if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}
}

// this function is responsible for reading the response body,
// so it also owns closing it before returning
func decodeElabftwJSONResponse(resp *http.Response, target any) error {
	defer closeResponseBody(resp)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		var apiErr elabftwErrorResponse
		if err := json.Unmarshal(body, &apiErr); err == nil {
			// Prefer a detailed description if available.
			if apiErr.Description != "" {
				return errors.New(apiErr.Description)
			}

			if apiErr.Message != "" {
				return errors.New(apiErr.Message)
			}
		}

		// Fallback if the response isn't JSON.
		msg := strings.TrimSpace(string(body))
		if msg != "" {
			return errors.New(msg)
		}

		return fmt.Errorf("eLabFTW returned HTTP %d", resp.StatusCode)
	}

	if target == nil {
		return nil
	}

	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("decode elabftw response: %w", err)
	}

	return nil
}

func jsonBody(v any) (*bytes.Reader, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal json body: %w", err)
	}
	return bytes.NewReader(b), nil
}

/* ---------- INFO ENDPOINT ---------- */
func (a *App) FetchElabftwInfo(profileUUID string, instanceID int64) (*ElabftwInfo, error) {
	resp, err := a.elabftwRequest(profileUUID, instanceID, http.MethodGet, "/info", nil, false)
	if err != nil {
		return nil, err
	}

	var out ElabftwInfo
	out.Raw = map[string]any{}

	if err := decodeElabftwJSONResponse(resp, &out.Raw); err != nil {
		return nil, err
	}

	return &out, nil
}
