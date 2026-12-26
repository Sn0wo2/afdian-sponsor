package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"testing"
)

type mockTransport struct{ names []string }

func (m mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		_ = req.Body.Close()
	}

	var body bytes.Buffer

	if req.URL.Host == "avatar.invalid" {
		id, err := strconv.Atoi(req.URL.Path[1:])
		if err != nil {
			return nil, err
		}

		img := image.NewRGBA(image.Rect(0, 0, 256, 256))
		hue := float64(id) * 2.4
		tint := func(light, saturation float64) color.RGBA {
			return color.RGBA{uint8(light + saturation*math.Cos(hue)), uint8(light + saturation*math.Cos(hue-2.094)), uint8(light + saturation*math.Cos(hue+2.094)), 255}
		}

		ink, paper, accent := tint(54, 30), tint(231, 22), tint(153, 78)
		for y := range 256 {
			sky := tint(125+float64(y)*.43, 50)
			for x := range 256 {
				c := sky
				u, v := x-128, y-143

				switch id % 3 {
				case 0:
					sun := x - 76 - id*4
					if sun*sun+(y-87)*(y-87) < 1450 {
						c = paper
					}

					if y > 148+int(32*math.Sin(float64(x)*.024+hue)) {
						c = accent
					}

					if y > 179+int(26*math.Cos(float64(x)*.032+hue)) {
						c = ink
					}
				case 1:
					a := int(math.Abs(float64(u)))
					if u*u+v*v < 87*87 || (a < 78 && v > -112+2*int(math.Abs(float64(a-63))) && v < 0) {
						c = paper
						if id%2 == 0 {
							c = accent
						}

						if (a-34)*(a-34)+(v+5)*(v+5) < 67 || (a < 9 && v > 6 && v < 17-a) || (a > 44 && v > 12 && v < 16) {
							c = ink
						}
					}
				case 2:
					if (x*37+y*71+id)%457 == 0 {
						c = paper
					}

					r := u*u + (v+15)*(v+15)
					b := v + 15 + u/3

					ring := u*u + 10*b*b
					if ring > 10500 && ring < 13300 {
						c = paper
					}

					if r < 68*68 && (b <= 0 || ring <= 10500 || ring >= 13300) {
						c = accent
						if b < -18 || b > 37 {
							c = ink
						}
					}
				}

				img.SetRGBA(x, y, c)
			}
		}

		if err := png.Encode(&body, img); err != nil {
			return nil, err
		}
	} else {
		list := make([]map[string]any, len(m.names))
		for i, name := range m.names {
			list[i] = map[string]any{
				"user":           map[string]string{"name": name, "avatar": "https://avatar.invalid/" + strconv.Itoa(i)},
				"all_sum_amount": "10", "last_pay_time": len(list) - i,
			}
			if i < len(list)/2 {
				list[i]["current_plan"] = map[string]string{"name": "Supporter"}
			}
		}

		data := map[string]any{"total_count": len(list), "total_page": 1, "list": list}
		if err := json.NewEncoder(&body).Encode(map[string]any{"ec": 200, "em": "success", "data": data}); err != nil {
			return nil, err
		}
	}

	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(&body), Header: make(http.Header), Request: req}, nil
}

func TestMock(t *testing.T) {
	original := http.DefaultTransport
	names := strings.Fields("Mori 小满 Sora 北辰 Niko 晚风 Luna 松子 Aki 海盐 Yuki 小鹿 Cyan 星野 Kira 阿橙 Milo 白露 June 青禾 Riku 夏至 Noa 山茶 Theo 雨眠 Echo 南栀 Rei 竹月") //nolint:gosmopolitan // Mixed-script display names exercise the embedded font.
	http.DefaultTransport = mockTransport{names}

	t.Cleanup(func() { http.DefaultTransport = original })

	const output = "afdian-sponsor.mock.svg"

	if os.Getenv("AFDIAN_MOCK_PREVIEW") == "1" {
		t.Chdir("..")
	} else {
		t.Chdir(t.TempDir())
	}

	t.Setenv("AFDIAN_OUTPUT", output)
	t.Setenv("AFDIAN_USER_ID", "mock")
	t.Setenv("AFDIAN_API_TOKEN", "mock")
	t.Setenv("AFDIAN_TOTAL_SPONSORS", strconv.Itoa(len(names)))
	t.Setenv("AFDIAN_SORT", "time")

	if err := run(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}

	var svg struct {
		Groups []struct {
			Title string `xml:"g>title"`
			Image struct {
				Href string `xml:"href,attr"`
			} `xml:"g>image"`
			Text struct {
				Class string `xml:"class,attr"`
			} `xml:"g>text"`
		} `xml:"g"`
	}
	if err := xml.Unmarshal(data, &svg); err != nil {
		t.Fatal(err)
	}

	if len(svg.Groups) != len(names) {
		t.Fatalf("got %d sponsors, want %d", len(svg.Groups), len(names))
	}

	for i, g := range svg.Groups {
		class := "active-text"
		if i >= len(names)/2 {
			class = "expired-text"
		}

		if g.Title != names[i] || g.Text.Class != class || !strings.HasPrefix(g.Image.Href, "data:image/") {
			t.Fatalf("unexpected sponsor %d: %q (%s)", i, g.Title, g.Text.Class)
		}
	}
}
