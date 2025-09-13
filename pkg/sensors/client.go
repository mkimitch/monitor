package sensors

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	baseURL string
	client  *http.Client
}

func NewClient(baseURL string) *Client {
	return &Client{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

// GetSnapshot fetches current sensor data
func (c *Client) GetSnapshot(ctx context.Context) (*SensorData, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/sensors", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data SensorData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}
	return &data, nil
}

// StreamData streams sensor updates via SSE
func (c *Client) StreamData(ctx context.Context) (<-chan *SensorData, <-chan error) {
	dataChan := make(chan *SensorData)
	errChan := make(chan error, 1)

	go func() {
		defer close(dataChan)
		defer close(errChan)

		req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/api/stream", nil)
		if err != nil {
			errChan <- err
			return
		}

		resp, err := c.client.Do(req)
		if err != nil {
			errChan <- err
			return
		}
		defer resp.Body.Close()

		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: ") {
				jsonData := strings.TrimPrefix(line, "data: ")
				var data SensorData
				if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
					errChan <- fmt.Errorf("parse error: %w", err)
					return
				}
				select {
				case dataChan <- &data:
				case <-ctx.Done():
					return
				}
			}
		}

		if err := scanner.Err(); err != nil {
			errChan <- err
		}
	}()

	return dataChan, errChan
}

// GetCPUTemp returns average CPU temperature
func (d *SensorData) GetCPUTemp() (float32, bool) {
	var temps []float32
	for _, t := range d.Temperature {
		if strings.Contains(strings.ToLower(t.Hardware), "cpu") {
			temps = append(temps, t.Value)
		}
	}
	if len(temps) == 0 {
		return 0, false
	}
	var sum float32
	for _, t := range temps {
		sum += t
	}
	return sum / float32(len(temps)), true
}

// GetCPULoad returns average CPU load percentage
func (d *SensorData) GetCPULoad() (float32, bool) {
	for _, l := range d.Load {
		if strings.Contains(strings.ToLower(l.Name), "cpu total") {
			return l.Value, true
		}
	}
	return 0, false
}

type SensorData struct {
	Timestamp   time.Time        `json:"Timestamp"`
	Temperature []SensorReading  `json:"Temperature"`
	Load        []SensorReading  `json:"Load"`
	Clock       []SensorReading  `json:"Clock"`
	Power       []SensorReading  `json:"Power"`
	Fan         []SensorReading  `json:"Fan"`
	Voltage     []SensorReading  `json:"Voltage"`
	Storage     []SensorReading  `json:"Storage"`
}

type SensorReading struct {
	Hardware string  `json:"Hardware"`
	Name     string  `json:"Name"`
	Type     string  `json:"Type"`
	Value    float32 `json:"Value"`
	Unit     string  `json:"Unit"`
}
