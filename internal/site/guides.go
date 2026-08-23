package site

import (
	"fmt"
	"sort"
	"strings"

	"tintaequivalente/internal/catalog"
	"tintaequivalente/internal/color"
)

// guide is one written article. Everything else on this site is generated: a
// paint page is the same three sentences with different measurements in them,
// which is the right shape for "what replaces this pot" and the wrong shape for
// "why is that the answer". These are written by hand, one file per article
// under tmpl/guides/, and the metadata sits here so the index, the sitemap and
// the page itself cannot end up disagreeing about a title.
//
// Adding one is two steps: an entry here and tmpl/guides/<slug>.html defining
// "body". A slug with no file fails in New(), and a body that links to a page
// that does not exist fails in verify(), so neither mistake can ship.
type guide struct {
	Slug  string
	Title string
	// Desc goes nowhere but the meta description and the Article JSON-LD, so its
	// only reader is the search result: write it to descRunes or Google cuts it
	// off mid-word. TestGuideDescFitsTheSnippet is what says so.
	Desc      string
	Heading   string
	Lede      string
	Published string
}

var guides = []guide{{
	Slug:    "how-close-is-close-enough",
	Title:   "How close is close enough? What ΔE means at the workbench",
	Desc:    "Why subtracting two hex codes gives the wrong answer, what CIEDE2000 measures instead, and how close a paint match has to be to survive on a model.",
	Heading: "How close is close enough?",
	Lede:    "Every match on this site carries a number. This is what it measures, and what it cannot see.",
	// The date the article was written. It is not a build timestamp: rebuilding
	// the site does not make a two-month-old article new, and telling Google it
	// does is the fastest way to be trusted on neither.
	Published: "2026-08-18",
}, {
	Slug:      "substituting-a-paint",
	Title:     "Substituting a paint: choosing a replacement that survives the model",
	Desc:      "How to replace a discontinued or unavailable miniature paint: name the job the pot is doing, set the tolerance from that, and test before you commit.",
	Heading:   "Substituting a paint",
	Lede:      "The nearest colour is rarely the whole answer. This is the order to decide things in when the pot is discontinued, out of stock, or simply not the range you own.",
	Published: "2026-08-18",
}, {
	Slug:      "what-a-hex-code-misses",
	Title:     "What a hex code misses: opacity, finish, metallics and the drift as it dries",
	Desc:      "What a hex code cannot tell you: whether a paint covers, how its finish shifts the colour, or why two matching pots come apart under a different lamp.",
	Heading:   "What a hex code misses",
	Lede:      "Six digits record how a colour looked once, on a flat dry sample, under one light. This is everything about the pot that never reaches them.",
	Published: "2026-08-18",
}, {
	Slug:      "contrast-speedpaint-xpress",
	Title:     "Contrast, Speedpaint and Xpress: the one-coat paints, and what a match between them is worth",
	Desc:      "How Citadel Contrast, Army Painter Speedpaint, Vallejo Xpress Color and Scale75 Instant Colors work, and what a close match between two of them is worth.",
	Heading:   "Contrast, Speedpaint and Xpress",
	Lede:      "Three ranges sell the same trick: base coat and shadow in one pass. That trick is also why a colour distance between two of them promises less than the same number anywhere else on this site.",
	Published: "2026-08-19",
}, {
	Slug:      "paint-ranges-explained",
	Title:     "Paint ranges explained: what Base, Layer, Air, Contrast and the rest are for",
	Desc:      "What a paint range is — consistency, pigment load and the job the pot is built for — and what Citadel, Vallejo and The Army Painter put in theirs.",
	Heading:   "Paint ranges explained",
	Lede:      "A brand is not one paint. It is several different products wearing the same logo, and the range is the word that tells them apart. A colour distance cannot read it, so you have to.",
	Published: "2026-08-19",
}, {
	Slug:      "washes-and-shades",
	Title:     "Washes and shades: why the nearest colour to a wash is usually the wrong pot",
	Desc:      "Why a wash's recorded colour describes how it was sampled more than what it does, and how to choose a substitute for one on this site.",
	Heading:   "Washes and shades",
	Lede:      "A wash is not painted onto a surface. It is let into the recesses, and most of it ends up somewhere you did not put it. That changes what the number beside it is comparing.",
	Published: "2026-08-20",
}, {
	Slug:      "airbrush-ranges",
	Title:     "Air ranges: Model Air, Game Air, Warpaints Air, and when the Air pot is a different colour",
	Desc:      "What Air means on a paint label — thinned for the airbrush, or made for aircraft — and when a brand's Air pot is a different colour from the brush one.",
	Heading:   "Air ranges",
	Lede:      "Air on a label answers two different questions, and only one of them is about how the paint sprays. Which one you are looking at decides what a match to it is worth.",
	Published: "2026-08-21",
}, {
	Slug:      "metallic-paints",
	Title:     "Metallic paints: why the nearest colour to a silver is usually a flat grey",
	Desc:      "Why a metallic's recorded colour is only its flat-on tint, why the closest match to a silver is often a matte grey, and how to spot one in a match list.",
	Heading:   "Metallic paints",
	Lede:      "A metallic is a colour that changes with the angle you hold it at, and this site holds one number for it. Worse, the label beside that number usually does not say the pot has flake in it.",
	Published: "2026-08-21",
}, {
	Slug:      "craft-paint-on-miniatures",
	Title:     "Craft paint on miniatures: when the closest colour is a bottle from the art aisle",
	Desc:      "Why FolkArt, Golden, Apple Barrel, Liquitex and Arteza win so many matches here, what such a match promises, and where a craft bottle belongs on a model.",
	Heading:   "Craft paint on miniatures",
	Lede:      "Five of the ranges this site matches against are sold for decorating wood and painting canvas, not models. They are also, often enough, the closest colour to the pot you are trying to replace.",
	Published: "2026-08-21",
}, {
	Slug:      "switching-brands",
	Title:     "Switching paint brands: why a conversion chart only runs one way",
	Desc:      "A conversion chart answers a different amount in each direction. How much of one range another really covers, and how to pick which way to switch.",
	Heading:   "Switching brands",
	Lede:      "Citadel to Vallejo and Vallejo to Citadel look like the same chart read from either end. They are two different answers, and the gap between them decides which way is worth moving.",
	Published: "2026-08-21",
}, {
	Slug:      "how-the-matching-works",
	Title:     "How the matching works: where the colour values come from and what happens to them",
	Desc:      "Where this site's colour values come from, which rows never reach a page, how two of them become a ΔE, and what the site's own answers add up to.",
	Heading:   "How the matching works",
	Lede:      "Every page here ends in a number. This is the whole path that number takes, from a sampled colour value to the word printed beside it — and what gets dropped on the way.",
	Published: "2026-08-22",
}, {
	Slug:      "same-colour-different-pot",
	Title:     "Same colour, different pot: when one paint is sold in several ranges",
	Desc:      "Why Citadel Air and Base, Vallejo Game Air and Game Color or Mr Color and Acrysion can share one colour value, and what still differs in the pot.",
	Heading:   "Same colour, different pot",
	Lede:      "A page on this site can name four ranges at once. The colour value is the same in all of them, and almost nothing else has to be.",
	Published: "2026-08-23",
}}

const guideAuthor = "Paulo Salum"

// rangeCount is one range label — or, for multiLabel, one whole set of them —
// and how many of this site's colours carry it.
// It exists so the ranges guide can print sizes without any number being typed
// into the prose: a figure written into an article is correct on the day it is
// written and quietly wrong after the next dataset update, with nothing failing
// to say so. Counted from the same catalogue the pages are built from, it can
// only ever disagree with the site if the site is wrong too.
type rangeCount struct {
	// Brand is set only where the table crosses brands. The ranges guide prints
	// one table per brand and has already said whose it is in the sentence above
	// it; the washes guide puts every maker in one list and cannot.
	Brand string
	Name  string
	N     int
	// Shared is set only by airSizes: how many of the N colours sit on a page
	// that also carries a label outside the air ranges, which is this site's way
	// of saying the catalogue records the airbrush pot and a brush pot at one
	// identical value. It is the whole point of that table and meaningless in
	// the other two, so it stays zero there.
	Shared int
	// Nearest is set only by craftSizes: how many of the site's other colours
	// this range is the first one offered for. It is a different question from
	// N — not how much of the catalogue a maker fills, but how much of the
	// site's answer it wins — and the craft guide is built on the gap between
	// the two.
	Nearest int
}

// rangeGuideBrands are the brands the ranges guide walks through in prose. A
// brand this build does not carry is skipped rather than invented, the way
// popular() skips a pairing it has no paints for.
var rangeGuideBrands = []string{"Citadel", "Vallejo", "The Army Painter", "Mr. Hobby"}

const (
	// Below this the label is a handful of specialist pots, and listing it says
	// less about the brand than the row costs to read.
	rangeGuideMinimum = 10
	// Where a table stops being a summary of a brand and starts being its
	// inventory. The labels past it are the long tail the prose does not cover.
	rangeGuideRows = 8
)

// rangeSizes measures each guide brand's range labels for the table in the
// ranges guide.
func (g *Generator) rangeSizes() map[string][]rangeCount {
	own := map[string][]catalog.Paint{}
	for _, name := range rangeGuideBrands {
		own[name] = nil
	}
	for _, p := range g.paints {
		if _, ok := own[p.Brand]; ok {
			own[p.Brand] = append(own[p.Brand], p)
		}
	}
	out := map[string][]rangeCount{}
	for brand, ps := range own {
		var rows []rangeCount
		for r, n := range subRanges(ps, sellable) {
			if n >= rangeGuideMinimum {
				rows = append(rows, rangeCount{Name: r, N: n})
			}
		}
		// Ties break on the name so the page is identical between builds.
		sort.Slice(rows, func(i, j int) bool {
			if rows[i].N != rows[j].N {
				return rows[i].N > rows[j].N
			}
			return rows[i].Name < rows[j].Name
		})
		if len(rows) > rangeGuideRows {
			rows = rows[:rangeGuideRows]
		}
		if len(rows) > 0 {
			out[brand] = rows
		}
	}
	return out
}

// labelTableMinimum keeps a label out of a cross-brand table when only one
// colour on this site carries it. One pot is a stray row in a reference table,
// and the tail of them is long: a wash that shares a page with an opaque paint
// brings its label along, and that page counts for both.
const labelTableMinimum = 2

// labelSizes lists every range on this site whose label answers is, across all
// brands, largest first. Two guides are built around such a table — washes and
// metallics — and both exist for the same reason rangeSizes does: the argument
// is that the label is the only warning a match row carries, so the list of
// labels had better come from the build rather than from what was true on the
// day it was written.
//
// Discontinued labels stay in. The Citadel washes that carry the most useful
// evidence in that whole article are discontinued, and a reader who owns one is
// exactly who is looking for a replacement.
func (g *Generator) labelSizes(is func(string) bool) []rangeCount {
	own := map[string][]catalog.Paint{}
	for _, p := range g.paints {
		own[p.Brand] = append(own[p.Brand], p)
	}
	var rows []rangeCount
	for brand, ps := range own {
		for r, n := range subRanges(ps, rangeName) {
			if n >= labelTableMinimum && is(r) {
				rows = append(rows, rangeCount{Brand: brand, Name: r, N: n})
			}
		}
	}
	// Ties break on brand then label so the page is identical between builds.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].N != rows[j].N {
			return rows[i].N > rows[j].N
		}
		if rows[i].Brand != rows[j].Brand {
			return rows[i].Brand < rows[j].Brand
		}
		return rows[i].Name < rows[j].Name
	})
	return rows
}

// airGuideMinimum keeps a stray label out of the airbrush table for the same
// reason washGuideMinimum does: one colour under a label is a row that costs
// more to read than it says.
const airGuideMinimum = 2

// airSizes lists every range on this site whose label carries the word Air,
// with how many colours it holds and how many of those share their page with a
// pot from outside the air ranges. That second figure is the article's evidence
// and it cannot be written into the prose, because it is not a fact about
// paint: it is a fact about whether this catalogue happens to record the
// airbrush version and the brush version of one colour at the same value. It
// moves whenever the dataset does, and a number typed into a sentence would not.
func (g *Generator) airSizes() []rangeCount {
	type tally struct {
		brand, label string
		n, shared    int
	}
	at := map[string]*tally{}
	for _, p := range g.paints {
		labels := labelsOf(p, rangeName)
		var air []string
		brush := false
		for _, l := range labels {
			if isAir(l) {
				air = append(air, l)
			} else {
				brush = true
			}
		}
		for _, l := range air {
			key := p.Brand + "\x00" + l
			t := at[key]
			if t == nil {
				t = &tally{brand: p.Brand, label: l}
				at[key] = t
			}
			t.n++
			if brush {
				t.shared++
			}
		}
	}
	var rows []rangeCount
	for _, t := range at {
		if t.n >= airGuideMinimum {
			rows = append(rows, rangeCount{Brand: t.brand, Name: t.label, N: t.n, Shared: t.shared})
		}
	}
	// Ties break on brand then label so the page is identical between builds.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].N != rows[j].N {
			return rows[i].N > rows[j].N
		}
		if rows[i].Brand != rows[j].Brand {
			return rows[i].Brand < rows[j].Brand
		}
		return rows[i].Name < rows[j].Name
	})
	return rows
}

// craftSizes measures what the craft aisle answers on this site: for each of
// the craft and fine-art lines, how many colours it holds here and how many of
// the site's other colours it is the first range offered for.
//
// That second figure is the craft guide's evidence, and it is the reason the
// table is counted rather than written. It is not a fact about paint. It is a
// fact about how densely a decorative range happens to cover the colour space
// beside the miniature ranges it is being ranked against, and it moves whenever
// either side of that does — which a number typed into a sentence would not.
func (g *Generator) craftSizes() []rangeCount {
	colours := map[string]int{}
	nearest := map[string]int{}
	for i, p := range g.paints {
		// A craft page's own nearest range is usually another craft range, and
		// counting that would measure the aisle against itself.
		if unsearched[p.BrandSlug] {
			colours[p.Brand]++
			continue
		}
		if t := g.tables[i]; len(t.Cross) > 0 && unsearched[t.Cross[0].Slug] {
			nearest[t.Cross[0].Brand]++
		}
	}
	var rows []rangeCount
	for b, n := range colours {
		rows = append(rows, rangeCount{Brand: b, N: n, Nearest: nearest[b]})
	}
	// Sorted by what the table is arguing, not by size: ties break on the name
	// so the page is identical between builds.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Nearest != rows[j].Nearest {
			return rows[i].Nearest > rows[j].Nearest
		}
		return rows[i].Brand < rows[j].Brand
	})
	return rows
}

// bandCount is one of the perceptual bands this site prints beside a match, and
// how many of its colours have their own best answer inside that band.
type bandCount struct {
	Name string
	// Span is the stretch of distance the band covers, formatted from the
	// thresholds below rather than typed into the column, so the label on a row
	// cannot say one thing while the counting behind it does another.
	Span  string
	N     int
	Share float64
}

// qualityBands are the bands color.Quality names, in order, each with the
// distance it runs up to; the last one is open-ended and carries no bound. The
// thresholds are a second copy of the ones inside that function, because a
// switch cannot be asked where its own edges are, and
// TestQualityBandsMatchTheScale is what keeps the two copies from drifting.
var qualityBands = []struct {
	Name  string
	Upper float64
}{
	{"indistinguishable", 1},
	{"near-perfect", 2},
	{"very close", 3.5},
	{"close", 5},
	{"similar", 10},
	{"far", 0},
}

// answerBands measures what this site actually answers with: for every colour
// published here, how good the nearest colour in any other maker's range is.
// It is the one figure no other page can carry, because every other page is
// about a single paint, and it is the only claim a page about the method really
// has to support — not that the arithmetic is standard, but what comes out of
// it.
//
// The bucketing asks color.Quality instead of comparing against the thresholds
// in the table above, so a colour lands in the row its own page would put it in.
func (g *Generator) answerBands() []bandCount {
	n := map[string]int{}
	total := 0
	for _, t := range g.tables {
		// A single-brand catalogue would answer nothing, and dividing by that
		// total below is how it would show up.
		if len(t.Cross) == 0 {
			continue
		}
		n[color.Quality(t.Cross[0].Best[0].DE)]++
		total++
	}
	if total == 0 {
		return nil
	}
	rows := make([]bandCount, 0, len(qualityBands))
	lo := 0.0
	for _, b := range qualityBands {
		span := fmt.Sprintf("%g to %g", lo, b.Upper)
		switch {
		case lo == 0:
			span = fmt.Sprintf("under %g", b.Upper)
		case b.Upper == 0:
			span = fmt.Sprintf("%g and over", lo)
		}
		rows = append(rows, bandCount{
			Name:  b.Name,
			Span:  span,
			N:     n[b.Name],
			Share: 100 * float64(n[b.Name]) / float64(total),
		})
		lo = b.Upper
	}
	return rows
}

const (
	// Below this a combination is one or two pots wearing an unusual pair of
	// labels, which says less about how a maker reuses a colour than the row
	// costs to read.
	multiGuideMinimum = 3
	// Where the table stops summarising and starts listing. What follows it is
	// a long tail of combinations holding a single colour each.
	multiGuideRows = 12
)

// multiLabel groups the colours published here under more than one range label
// by the exact set of labels they carry, largest group first, and also returns
// how many such pages there are in total.
//
// It is counted rather than written for the reason the tables above are: which
// lines a maker happens to reuse a colour across is a fact about the current
// catalogue, and a combination typed into a sentence would survive the next
// dataset unchanged and wrong.
//
// A page counts only once two of its labels survive rangeName. A few rows fold
// into a page whose halves carried the same label — a duplicated row rather
// than a colour sold twice — and a table of label sets has nothing to say about
// those.
func (g *Generator) multiLabel() ([]rangeCount, int) {
	at := map[string]*rangeCount{}
	pages := 0
	for _, p := range g.paints {
		ls := labelsOf(p, rangeName)
		if len(ls) < 2 {
			continue
		}
		pages++
		set := strings.Join(ls, catalog.RangeSep)
		key := p.Brand + "\x00" + set
		r := at[key]
		if r == nil {
			r = &rangeCount{Brand: p.Brand, Name: set}
			at[key] = r
		}
		r.N++
	}
	var rows []rangeCount
	for _, r := range at {
		if r.N >= multiGuideMinimum {
			rows = append(rows, *r)
		}
	}
	// Ties break on brand then labels so the page is identical between builds.
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].N != rows[j].N {
			return rows[i].N > rows[j].N
		}
		if rows[i].Brand != rows[j].Brand {
			return rows[i].Brand < rows[j].Brand
		}
		return rows[i].Name < rows[j].Name
	})
	if len(rows) > multiGuideRows {
		rows = rows[:multiGuideRows]
	}
	return rows, pages
}

// folded is how many catalogue rows this build merged into a page they share.
// The guide that explains the merge prints it, for the reason the tables above
// exist: the size of that fold is a fact about the current dataset, and a
// number written into the sentence would keep its old value after the next one.
func (g *Generator) folded() int {
	n := 0
	for _, p := range g.paints {
		n += p.Folded
	}
	return n
}

// pairCover is one direction of one conversion chart. The brand-switching
// guide prints both directions of a pair one under the other, because that is
// the whole argument: they are different numbers, and a reader who has opened
// only one of the two charts has no way to find that out.
type pairCover struct {
	From, To string
	chartCover
}

// switchCoverage reads what chartPages already measured for the pairs the home
// page calls the popular ones, and returns both directions of each. It measures
// nothing itself on purpose — a second count of the same chart is a second
// answer waiting to disagree with the page it sends the reader to.
//
// A pair is dropped unless both of its charts exist. One direction on its own
// is a row that cannot show an asymmetry, which is the only thing this table is
// for.
func (g *Generator) switchCoverage() []pairCover {
	slug := map[string]string{}
	for _, b := range g.brands {
		slug[b.Name] = b.Slug
	}
	seen := map[string]bool{}
	var out []pairCover
	for _, w := range popularPairs {
		a, b := w[0], w[1]
		key := a + "\x00" + b
		if a > b {
			key = b + "\x00" + a
		}
		if seen[key] {
			continue
		}
		seen[key] = true
		there, okThere := g.coverage[chartPath(slug[a], slug[b])]
		back, okBack := g.coverage[chartPath(slug[b], slug[a])]
		if !okThere || !okBack {
			continue
		}
		out = append(out, pairCover{From: a, To: b, chartCover: there},
			pairCover{From: b, To: a, chartCover: back})
	}
	return out
}

func (g *Generator) guidePages() error {
	type data struct {
		common
		Guide  guide
		Ranges map[string][]rangeCount
		Washes []rangeCount
		Air    []rangeCount
		Metal  []rangeCount
		Craft  []rangeCount
		Switch []pairCover
		Bands  []bandCount
		Folded int

		// Labels is the table of range-label combinations and LabelPages the
		// number of pages carrying one, which is the figure its guide leads on.
		Labels     []rangeCount
		LabelPages int
	}
	sizes := g.rangeSizes()
	washes := g.labelSizes(isWash)
	air := g.airSizes()
	metal := g.labelSizes(isMetal)
	craft := g.craftSizes()
	pairs := g.switchCoverage()
	bands := g.answerBands()
	folded := g.folded()
	labels, labelPages := g.multiLabel()
	// Each of these guides is built around its table and reads as an argument
	// with its evidence removed without it. {{with}} over an empty slice is
	// silence, so a dataset that stops carrying those labels — or a wiring
	// mistake here — would publish the article gutted and leave the build green.
	if len(washes) == 0 {
		return fmt.Errorf("no wash ranges in this catalogue: the washes guide would publish without its table")
	}
	if len(air) == 0 {
		return fmt.Errorf("no air ranges in this catalogue: the airbrush guide would publish without its table")
	}
	if len(metal) == 0 {
		return fmt.Errorf("no metallic ranges in this catalogue: the metallics guide would publish without its table")
	}
	if len(craft) == 0 {
		return fmt.Errorf("no craft ranges in this catalogue: the craft guide would publish without its table")
	}
	if len(pairs) == 0 {
		return fmt.Errorf("no popular pair has charts in both directions: the brand-switching guide would publish without its table")
	}
	if len(bands) == 0 {
		return fmt.Errorf("no paint has a match outside its own brand: the guide to the method would publish without its table")
	}
	if len(labels) == 0 {
		return fmt.Errorf("no colour here is published under two range labels: the guide to those pages would publish without its table")
	}
	for _, gd := range guides {
		path := "/guides/" + gd.Slug + "/"
		article := fmt.Sprintf(
			`{"@type":"Article","headline":%q,"description":%q,"datePublished":%q,`+
				`"author":{"@type":"Person","name":%q},"mainEntityOfPage":%q}`,
			gd.Title, gd.Desc, gd.Published, guideAuthor, g.cfg.BaseURL+path)
		err := g.render("guide:"+gd.Slug, "guides/"+gd.Slug+"/index.html", data{
			common: common{
				Title: gd.Title, Desc: gd.Desc, Path: path, Site: g.meta,
				JSONLD: graph(g.crumbList("Guides", "/guides/", gd.Heading), article),
			},
			Guide: gd, Ranges: sizes, Washes: washes, Air: air, Metal: metal, Craft: craft,
			Switch: pairs, Bands: bands, Folded: folded,
			Labels: labels, LabelPages: labelPages,
		})
		if err != nil {
			return err
		}
	}

	links := make([]Link, 0, len(guides))
	for _, gd := range guides {
		links = append(links, Link{URL: "/guides/" + gd.Slug + "/", From: gd.Heading, Note: gd.Lede})
	}
	type list struct {
		common
		Heading string
		Lede    string
		Links   []Link
	}
	return g.render("list", "guides/index.html", list{
		common: common{
			Title: "Paint matching guides — how to read a colour distance",
			Desc:  "How cross-brand paint matching works, what a colour distance can and cannot tell you, and how to choose a substitute that survives on the model.",
			Path:  "/guides/", Site: g.meta,
		},
		Heading: "Guides",
		Lede:    "The pages on this site answer which paint is closest. These answer whether closest is close enough, and what the number is measuring when it says so.",
		Links:   links,
	})
}
