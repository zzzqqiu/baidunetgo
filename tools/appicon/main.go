// Command appicon draws the layered cloud mark used by the app and its
// installers. Run it from the repository root to refresh resources/icon.png.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

const (
	size = 1024
	body = 412 // half the squircle's side
	ss   = 4   // samples per pixel along each axis
)

// Colors of the squircle from top to bottom, around the app's accent.
var top, bottom = rgb(0x42, 0xb4, 0xe8), rgb(0x13, 0x54, 0xbd)

type vec struct{ r, g, b float64 }

func rgb(r, g, b uint8) vec { return vec{float64(r) / 255, float64(g) / 255, float64(b) / 255} }

func mix(a, b vec, t float64) vec {
	return vec{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

// squircle is the signed distance, roughly, to the icon's body.
func squircle(x, y float64) float64 {
	const n = 5.0
	x, y = math.Abs(x-512), math.Abs(y-512)
	return math.Pow(math.Pow(x, n)+math.Pow(y, n), 1/n) - body
}

func circle(x, y, cx, cy, r float64) float64 { return math.Hypot(x-cx, y-cy) - r }

func box(x, y, cx, cy, hw, hh, r float64) float64 {
	qx, qy := math.Abs(x-cx)-hw+r, math.Abs(y-cy)-hh+r
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
}

func capsule(x, y, ax, ay, bx, by, r float64) float64 {
	px, py, dx, dy := x-ax, y-ay, bx-ax, by-ay
	t := math.Max(0, math.Min(1, (px*dx+py*dy)/(dx*dx+dy*dy)))
	return math.Hypot(px-dx*t, py-dy*t) - r
}

// cloud joins the three lobes with a flat base.
func cloud(x, y float64) float64 {
	base := min(
		circle(x, y, 346, 571, 110),
		circle(x, y, 647, 552, 129),
		box(x, y, 496.5, 614, 150.5, 67, 0),
	)
	return smin(base, circle(x, y, 470, 477, 155), 24)
}

// smin joins two shapes with a fillet k px wide.
func smin(a, b, k float64) float64 {
	h := math.Max(k-math.Abs(a-b), 0) / k
	return math.Min(a, b) - h*h*k/4
}

// storageLines are the two strokes marking the contents of the cloud.
func storageLines(x, y float64) float64 {
	const r = 16
	return min(
		capsule(x, y, 390, 550, 539, 550, r),
		capsule(x, y, 390, 606, 495, 606, r),
	)
}

func smoothstep(a, b, x float64) float64 {
	t := math.Max(0, math.Min(1, (x-a)/(b-a)))
	return t * t * (3 - 2*t)
}

// over composites color c with alpha a over the premultiplied pixel p.
func over(p *[4]float64, c vec, a float64) {
	p[0] = c.r*a + p[0]*(1-a)
	p[1] = c.g*a + p[1]*(1-a)
	p[2] = c.b*a + p[2]*(1-a)
	p[3] = a + p[3]*(1-a)
}

// sample is the premultiplied color at a point.
func sample(x, y float64) [4]float64 {
	var p [4]float64
	// The body's shadow, soft and a little below it.
	if a := 0.38 * (1 - smoothstep(-24, 36, squircle(x, y-14))); a > 0 {
		over(&p, vec{}, a)
	}
	d := squircle(x, y)
	if d > 0 {
		return p
	}
	bg := mix(top, bottom, smoothstep(220, 1320, y+0.56*x))
	over(&p, bg, 1)
	// A narrow highlight along the upper edge of the tile.
	over(&p, vec{1, 1, 1}, 0.26*smoothstep(-6, 0, d)*(1-smoothstep(200, 740, y)))
	// The offset cloud gives the mark depth without weakening its silhouette.
	if cloud((x-588)/0.84+496, (y-436)/0.84+520) <= 0 {
		over(&p, mix(rgb(0xb5, 0xf4, 0xff), rgb(0x5c, 0xc4, 0xf4), smoothstep(260, 600, y)), 1)
	}
	if a := 0.24 * (1 - smoothstep(-12, 33, cloud(x, y-15))); a > 0 {
		over(&p, rgb(0x04, 0x33, 0x84), a)
	}
	if cloud(x, y) <= 0 {
		over(&p, mix(vec{1, 1, 1}, rgb(0xd9, 0xed, 0xff), smoothstep(410, 730, y)), 1)
		if storageLines(x, y) <= 0 {
			over(&p, rgb(0x27, 0x7e, 0xc5), 1)
		}
	}
	return p
}

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for py := range size {
		for px := range size {
			var acc [4]float64
			for sy := range ss {
				for sx := range ss {
					s := sample(float64(px)+(float64(sx)+0.5)/ss, float64(py)+(float64(sy)+0.5)/ss)
					for i := range acc {
						acc[i] += s[i]
					}
				}
			}
			a := acc[3] / (ss * ss)
			if a == 0 {
				continue
			}
			c := func(v float64) uint8 { return uint8(math.Round(math.Min(1, v/(ss*ss)/a) * 255)) }
			img.SetNRGBA(px, py, color.NRGBA{c(acc[0]), c(acc[1]), c(acc[2]), uint8(math.Round(a * 255))})
		}
	}
	if err := os.MkdirAll("resources", 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("resources/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
}
