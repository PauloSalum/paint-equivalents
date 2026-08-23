package site

import (
	"bytes"
	"html/template"
	"strconv"
	"strings"
	"testing"

	"tintaequivalente/internal/catalog"
	"tintaequivalente/internal/match"
)

func labelled(brand, ranges string, n int) []catalog.Paint {
	out := make([]catalog.Paint, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, catalog.Paint{Brand: brand, Range: ranges, Name: ranges + strconv.Itoa(i)})
	}
	return out
}

// The guide's table is a claim about which lines a maker reuses one colour
// across, so the grouping key is the whole set of labels: keyed on the first
// label instead, "Air / Base" and "Air / Layer" would collapse into one row
// saying something neither of them says. The page count beside it is a
// different question again — it counts every such page, including the ones
// whose combination is too rare to earn a row.
func TestMultiLabelGroupsPagesByTheirWholeLabelSet(t *testing.T) {
	var ps []catalog.Paint
	add := func(brand, ranges string, n int) { ps = append(ps, labelled(brand, ranges, n)...) }
	add("Citadel", "Air / Layer", 5)
	add("Citadel", "Air / Base", 4)
	// Ties on the count, so the row order has to fall back to the brand.
	add("Vallejo", "Game Air / Game Color", 4)
	add("Citadel", "Dry / Layer", 3)
	// A dead range is still two products, and a reader holding one is exactly
	// who is reading this: the labels come through rangeName, not sellable.
	add("Citadel", "Foundation (discontinued) / Layer", 3)
	// Under the minimum: no row, but still one of these pages.
	add("Citadel", "Base / Spray", 2)
	// One product. Neither a row nor a page.
	add("Citadel", "Layer", 6)
	// Folded rows whose halves carried the same label, and a label the rest of
	// the site discards: one surviving label each, so neither is two products.
	add("Italeri", "Italeri Acrylic Paint", 4)
	add("Tom Color", "s - UP", 7)

	rows, pages := (&Generator{paints: ps}).multiLabel()

	if pages != 21 {
		t.Errorf("multiLabel counted %d pages, want the 21 carrying two labels — single-label pages are not in this guide", pages)
	}
	want := []rangeCount{
		{Brand: "Citadel", Name: "Air / Layer", N: 5},
		{Brand: "Citadel", Name: "Air / Base", N: 4},
		{Brand: "Vallejo", Name: "Game Air / Game Color", N: 4},
		{Brand: "Citadel", Name: "Dry / Layer", N: 3},
		{Brand: "Citadel", Name: "Foundation (discontinued) / Layer", N: 3},
	}
	if len(rows) != len(want) {
		t.Fatalf("multiLabel returned %d rows, want %d:\n%+v", len(rows), len(want), rows)
	}
	for i, w := range want {
		if rows[i] != w {
			t.Errorf("row %d = %+v, want %+v", i, rows[i], w)
		}
	}
}

// The tail of these combinations is long and holds one colour each. A table
// that printed all of them would stop being the summary the paragraph above it
// promises.
func TestMultiLabelStopsAtTheRowLimit(t *testing.T) {
	var ps []catalog.Paint
	for i := 0; i < multiGuideRows+3; i++ {
		ps = append(ps, labelled("Citadel", "Base / Layer"+strconv.Itoa(i), multiGuideMinimum)...)
	}
	rows, pages := (&Generator{paints: ps}).multiLabel()
	if len(rows) != multiGuideRows {
		t.Errorf("multiLabel returned %d rows, want the %d the table stops at", len(rows), multiGuideRows)
	}
	if want := (multiGuideRows + 3) * multiGuideMinimum; pages != want {
		t.Errorf("the row limit also cut the page count to %d, want all %d pages counted", pages, want)
	}
}

// multi decides whether nine thousand paint pages carry the link to this guide.
// Too eager and it appears on pages about a single product; too strict and the
// pages it exists for do not get it.
func TestMultiSpotsAPaintSoldUnderMoreThanOneLabel(t *testing.T) {
	for _, tc := range []struct {
		brand, ranges string
		want          bool
	}{
		{"Citadel", "Air / Layer", true},
		{"Mr. Hobby", "Acrysion / Aqueous Hobby Color / Mr Color / Mr Color Spray", true},
		{"Citadel", "Layer", false},
		{"Citadel", "", false},
		// The brand's own name in front of the label is stripped before counting,
		// or every Vallejo page becomes two products.
		{"Vallejo", "Vallejo Model Color", false},
		// Rows that folded because they were duplicates of each other, not
		// because the colour is sold twice.
		{"Italeri", "Italeri Acrylic Paint", false},
		// The second half is not a range name, so there is no second product.
		{"Tom Color", "Model Color / s - UP", false},
	} {
		if got := multi(catalog.Paint{Brand: tc.brand, Range: tc.ranges}); got != tc.want {
			t.Errorf("multi(%s %q) = %v, want %v", tc.brand, tc.ranges, got, tc.want)
		}
	}
}

// The link hangs off an {{if}} in the highest-traffic template on the site, and
// a condition wired backwards is not a broken page: it is the link on the nine
// thousand pages it does not belong on and missing from the ones it does, with
// the build green.
func TestThePaintPageLinksTheGuideOnlyWhereItApplies(t *testing.T) {
	tp, err := template.New("paint").Funcs(tmplFuncs).ParseFS(tmplFS, "tmpl/layout.html", "tmpl/paint.html")
	if err != nil {
		t.Fatal(err)
	}
	render := func(ranges string) string {
		var buf bytes.Buffer
		data := struct {
			common
			Name       string
			Buy        string
			BuyBest    string
			BestName   string
			Summary    string
			FAQ        []qa
			Paint      catalog.Paint
			Table      match.Table
			Detailed   []match.BrandMatches
			Rest       []match.BrandMatches
			Charts     map[string]bool
			Set        *setLink
			CraftFirst bool
		}{
			common: common{Title: "t", Path: "/paint/citadel/x/"},
			Paint:  catalog.Paint{Brand: "Citadel", Hex: "#000000", Range: ranges},
			Name:   "X",
		}
		if err := tp.ExecuteTemplate(&buf, "layout", data); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}

	const link = `href="/guides/same-colour-different-pot/"`
	if page := render("Air / Layer"); !strings.Contains(page, link) {
		t.Error("a paint sold as both an Air and a Layer pot does not link the guide that explains the difference")
	}
	// Air, because the largest group of these pages carries an air label and
	// would lose this link to the warning above it if the two shared a chain.
	if page := render("Air / Layer"); !strings.Contains(page, `href="/guides/airbrush-ranges/"`) {
		t.Error("the air warning was lost when the multi-label link was added")
	}
	if page := render("Layer"); strings.Contains(page, link) {
		t.Error("a paint sold under one label links a guide about paints sold under several")
	}
}

// {{with}} over an empty slice is silence, not an error, and every guide table
// on this site has the same shape: Brand, a name and a count. Pointing this
// article at one of the others ships it with a plausible table full of the
// wrong evidence, and the build stays green.
func TestTheMultiLabelGuidePrintsItsOwnTable(t *testing.T) {
	const slug = "same-colour-different-pot"
	var gd guide
	for _, g := range guides {
		if g.Slug == slug {
			gd = g
		}
	}
	if gd.Slug == "" {
		t.Fatalf("no guide with slug %q", slug)
	}

	tp, err := template.ParseFS(tmplFS, "tmpl/layout.html", "tmpl/guide.html", "tmpl/guides/"+slug+".html")
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	data := struct {
		common
		Guide      guide
		Ranges     map[string][]rangeCount
		Washes     []rangeCount
		Air        []rangeCount
		Metal      []rangeCount
		Craft      []rangeCount
		Switch     []pairCover
		Bands      []bandCount
		Folded     int
		Labels     []rangeCount
		LabelPages int
	}{
		common: common{Title: gd.Title, Path: "/guides/" + slug + "/"},
		Guide:  gd,
		// Here to be absent: the wash and air tables print a brand, a label and a
		// count too, so the wrong slice renders as a table rather than as an error.
		Washes: []rangeCount{{Brand: "Wrong Wash Brand", Name: "Wrong Wash Label", N: 7777}},
		Air:    []rangeCount{{Brand: "Wrong Air Brand", Name: "Wrong Air Label", N: 6666}},
		// Also here to be absent, and the likeliest of the three to be reached
		// for by mistake: the article names two counts of the fold, this one
		// belongs to another article, and both are a bare int in the same
		// sentence shape.
		Folded:     9999,
		Labels:     []rangeCount{{Brand: "Marker Maker", Name: "Marker Label Set", N: 8123}},
		LabelPages: 4242,
	}
	if err := tp.ExecuteTemplate(&buf, "layout", data); err != nil {
		t.Fatal(err)
	}
	// Every column, because each carries a different part of the claim and the
	// other two would be filled in just as plausibly by the wrong field.
	for _, want := range []string{"Marker Maker", "Marker Label Set", strconv.Itoa(8123), strconv.Itoa(4242)} {
		if !bytes.Contains(buf.Bytes(), []byte(want)) {
			t.Errorf("the guide never prints %q from its own table", want)
		}
	}
	for _, unwanted := range []string{"Wrong Wash Brand", "Wrong Air Brand", strconv.Itoa(9999)} {
		if bytes.Contains(buf.Bytes(), []byte(unwanted)) {
			t.Errorf("the guide prints %q, which belongs to another article's table", unwanted)
		}
	}
}
