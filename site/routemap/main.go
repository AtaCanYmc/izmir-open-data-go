// Command routemap draws the ESHOT bus network from live data and writes the
// site hero (static/routes.svg) and the README banner (../assets/routes.svg).
//
// Run it from the site directory: go run ./routemap
package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"os"
	"strings"
	"time"

	izmir "github.com/AtaCanYmc/izmir-open-data-go"
)

const (
	highlighted = 200 // Mavişehir to the airport, around the gulf

	// Map window: the inner gulf. Longitudes shrink by cos(latitude).
	west, east, north = 26.72, 27.34, 38.56
	width             = 1600.0
	scaleX            = width / (east - west)
	scaleY            = scaleX / 0.783
	grid              = 2.0 // points snap to this grid, which merges shared streets
)

type point struct{ x, y int }

type box struct{ x, y, w, h int }

func project(lon, lat float64) point {
	snap := func(v float64) int { return int(math.Round(v/grid) * grid) }
	return point{snap((lon - west) * scaleX), snap((north - lat) * scaleY)}
}

// simplify drops points closer than tol to the line through their neighbours
// (Douglas-Peucker).
func simplify(p []point, tol float64) []point {
	if len(p) < 3 {
		return p
	}
	a, b := p[0], p[len(p)-1]
	dx, dy := float64(b.x-a.x), float64(b.y-a.y)
	far, at := 0.0, 0
	for i, q := range p[1 : len(p)-1] {
		qx, qy := float64(q.x-a.x), float64(q.y-a.y)
		d := math.Hypot(qx, qy)
		if l := math.Hypot(dx, dy); l > 0 {
			d = math.Abs(dx*qy-dy*qx) / l
		}
		if d > far {
			far, at = d, i+1
		}
	}
	if far <= tol {
		return []point{a, b}
	}
	left := simplify(p[:at+1], tol)
	return append(left[:len(left)-1:len(left)-1], simplify(p[at:], tol)...)
}

func pathData(lines [][]point, view box) string {
	var b strings.Builder
	for _, l := range lines {
		visible := false
		for _, p := range l {
			visible = visible || (p.x >= view.x && p.x <= view.x+view.w && p.y >= view.y && p.y <= view.y+view.h)
		}
		if !visible {
			continue
		}
		l = simplify(l, 1.2)
		fmt.Fprintf(&b, "M%d %dl", l[0].x, l[0].y)
		for i := 1; i < len(l); i++ {
			if i > 1 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%d %d", l[i].x-l[i-1].x, l[i].y-l[i-1].y)
		}
	}
	return b.String()
}

func svg(view box, ground string, network, line [][]point) string {
	bg := ""
	if ground != "" {
		bg = fmt.Sprintf(`<rect x="%d" y="%d" width="%d" height="%d" fill="%s"/>`, view.x, view.y, view.w, view.h, ground)
	}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="%d %d %d %d" fill="none" stroke-linecap="round" stroke-linejoin="round">%s<path stroke="#062f55" stroke-width="1.7" d="%s"/><path stroke="#fff" stroke-width="11" d="%s"/><path stroke="#e2491c" stroke-width="6" d="%[7]s"/></svg>
`, view.x, view.y, view.w, view.h, bg, pathData(network, view), pathData(line, view))
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	type route struct{ hat, yon int }
	type segment struct{ a, b point }
	last := map[route]point{}
	runs := map[route][]point{}
	seen := map[segment]bool{}
	var order []route
	var network [][]point
	var line []point

	flush := func(r route) {
		if len(runs[r]) > 1 {
			network = append(network, runs[r])
		}
		delete(runs, r)
	}
	for p, err := range izmir.New().Eshot.AllHatGuzergahlari(ctx) {
		if err != nil {
			log.Fatal(err)
		}
		r, q := route{p.HatNo, p.Yon}, project(p.Boylam, p.Enlem)
		prev, ok := last[r]
		last[r] = q
		if r.hat == highlighted && r.yon == 1 {
			line = append(line, q)
		}
		if !ok {
			order = append(order, r)
			continue
		}
		if prev == q {
			continue
		}
		s := segment{prev, q}
		if q.x < prev.x || (q.x == prev.x && q.y < prev.y) {
			s = segment{q, prev}
		}
		// A street shared by many lines is drawn once.
		if seen[s] {
			flush(r)
			continue
		}
		seen[s] = true
		if len(runs[r]) == 0 {
			runs[r] = []point{prev}
		}
		runs[r] = append(runs[r], q)
	}
	for _, r := range order {
		flush(r)
	}

	for path, data := range map[string]string{
		"static/routes.svg":    svg(box{0, 0, 1600, 900}, "", network, [][]point{line}),
		"../assets/routes.svg": svg(box{300, 140, 1300, 520}, "#46c8d2", network, [][]point{line}),
	} {
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %d KB\n", path, len(data)/1024)
	}
}
