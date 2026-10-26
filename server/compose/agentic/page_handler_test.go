package agentic

import (
	"strings"
	"testing"

	cmpTypes "github.com/crusttech/human/server/compose/types"
)

// blocksOf builds a block set from kind/xywh pairs, since kind and layout are
// all these tests care about.
func blocksOf(pairs ...any) cmpTypes.PageBlocks {
	out := make(cmpTypes.PageBlocks, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, cmpTypes.PageBlock{
			Kind: pairs[i].(string),
			XYWH: pairs[i+1].([4]int),
		})
	}
	return out
}

func TestAutoLayoutBlocksKeepsExplicitLayout(t *testing.T) {
	// A row of four tiles above a full-width list: the layout the tool
	// description tells an agent to send, which must arrive unchanged.
	in := blocksOf(
		"Metric", [4]int{0, 0, 12, 20},
		"Metric", [4]int{12, 0, 12, 20},
		"Metric", [4]int{24, 0, 12, 20},
		"Metric", [4]int{36, 0, 12, 20},
		"RecordList", [4]int{0, 20, 48, 30},
	)
	want := []([4]int){{0, 0, 12, 20}, {12, 0, 12, 20}, {24, 0, 12, 20}, {36, 0, 12, 20}, {0, 20, 48, 30}}

	for i, b := range autoLayoutBlocks(in) {
		if b.XYWH != want[i] {
			t.Errorf("block %d (%s): got xywh %v, want %v", i, b.Kind, b.XYWH, want[i])
		}
	}
}

func TestAutoLayoutBlocksFlowsBlocksWithoutWidth(t *testing.T) {
	// Nothing positioned: tiles flow four to a row, charts two to a row, and a
	// RecordList takes the full width on a row of its own.
	in := blocksOf(
		"Metric", [4]int{},
		"Metric", [4]int{},
		"Metric", [4]int{},
		"Metric", [4]int{},
		"Chart", [4]int{},
		"Chart", [4]int{},
		"RecordList", [4]int{},
	)
	want := []([4]int){
		{0, 0, 12, 20}, {12, 0, 12, 20}, {24, 0, 12, 20}, {36, 0, 12, 20},
		{0, 20, 24, 30}, {24, 20, 24, 30},
		{0, 50, 48, 30},
	}

	for i, b := range autoLayoutBlocks(in) {
		if b.XYWH != want[i] {
			t.Errorf("block %d (%s): got xywh %v, want %v", i, b.Kind, b.XYWH, want[i])
		}
	}
}

func TestAutoLayoutBlocksWrapsWhenRowFills(t *testing.T) {
	// Five quarter-width tiles: the fifth cannot fit beside the other four, so
	// it starts a new row below the tallest block of the one it left.
	got := autoLayoutBlocks(blocksOf(
		"Metric", [4]int{},
		"Metric", [4]int{},
		"Metric", [4]int{},
		"Metric", [4]int{},
		"Metric", [4]int{},
	))

	if got[4].XYWH != [4]int{0, 20, 12, 20} {
		t.Errorf("fifth tile: got xywh %v, want [0 20 12 20]", got[4].XYWH)
	}
}

func TestAutoLayoutBlocksPlacesAutoBlocksBelowExplicitOnes(t *testing.T) {
	// Mixed page: the auto-placed chart must clear the positioned list rather
	// than land on top of it, wherever the two sit in the array.
	got := autoLayoutBlocks(blocksOf(
		"Chart", [4]int{},
		"RecordList", [4]int{0, 0, 48, 30},
	))

	if got[0].XYWH != [4]int{0, 30, 24, 30} {
		t.Errorf("auto chart: got xywh %v, want [0 30 24 30]", got[0].XYWH)
	}
	if got[1].XYWH != [4]int{0, 0, 48, 30} {
		t.Errorf("explicit list moved: got xywh %v, want [0 0 48 30]", got[1].XYWH)
	}
}

func TestAutoLayoutBlocksFillsMissingHeightAndClampsOffGrid(t *testing.T) {
	got := autoLayoutBlocks(blocksOf(
		"Metric", [4]int{0, 0, 12, 0}, // width given, height missing
		"RecordList", [4]int{-2, 0, 96, 30}, // negative x, wider than the grid
	))

	if got[0].XYWH[3] != 20 {
		t.Errorf("missing height: got h %d, want the Metric default 20", got[0].XYWH[3])
	}
	if got[1].XYWH[0] != 0 || got[1].XYWH[2] != gridColumns {
		t.Errorf("off-grid block: got xywh %v, want x 0 and w %d", got[1].XYWH, gridColumns)
	}
}

func TestInheritBlockLayoutKeepsPositionOfEditedBlocks(t *testing.T) {
	existing := cmpTypes.PageBlocks{
		{BlockID: 1, Kind: "Metric", XYWH: [4]int{12, 40, 12, 20}},
		{BlockID: 2, Kind: "Chart", XYWH: [4]int{0, 0, 24, 30}},
	}
	// One block edited without layout, one moved deliberately, one new.
	incoming := cmpTypes.PageBlocks{
		{BlockID: 1, Kind: "Metric"},
		{BlockID: 2, Kind: "Chart", XYWH: [4]int{24, 0, 24, 30}},
		{Kind: "RecordList"},
	}

	inheritBlockLayout(existing, incoming)

	if incoming[0].XYWH != [4]int{12, 40, 12, 20} {
		t.Errorf("edited block moved: got xywh %v, want the stored [12 40 12 20]", incoming[0].XYWH)
	}
	if incoming[1].XYWH != [4]int{24, 0, 24, 30} {
		t.Errorf("explicit move lost: got xywh %v, want [24 0 24 30]", incoming[1].XYWH)
	}
	if incoming[2].XYWH != [4]int{} {
		t.Errorf("new block inherited a layout it has no claim to: %v", incoming[2].XYWH)
	}
}

// TestFoldBlockOptionAliases pins the rename half of ref resolution. The value
// being a real ID is not enough: the webapp reads options.moduleID and
// options.chartID, so a resolved ID left under "module"/"chart" renders as
// "No module selected" / "invalid ID" with the right ID sitting next to it.
func TestFoldBlockOptionAliases(t *testing.T) {
	tests := []struct {
		name    string
		options map[string]any
		want    map[string]any
	}{
		{
			name:    "module alias",
			options: map[string]any{"module": "expense"},
			want:    map[string]any{"moduleID": "expense"},
		},
		{
			name:    "chart alias",
			options: map[string]any{"chart": "spend_by_category"},
			want:    map[string]any{"chartID": "spend_by_category"},
		},
		{
			// The canonical key is the one the caller meant; the alias goes.
			name:    "both keys, canonical wins",
			options: map[string]any{"module": "expense", "moduleID": "12345"},
			want:    map[string]any{"moduleID": "12345"},
		},
		{
			name:    "canonical key alone is untouched",
			options: map[string]any{"moduleID": "12345"},
			want:    map[string]any{"moduleID": "12345"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			foldBlockOptionAliases(tc.options)

			if len(tc.options) != len(tc.want) {
				t.Fatalf("got options %v, want %v", tc.options, tc.want)
			}
			for k, v := range tc.want {
				if tc.options[k] != v {
					t.Errorf("option %q: got %v, want %v", k, tc.options[k], v)
				}
			}
		})
	}
}

func TestParsePageConfigChecksNavIcons(t *testing.T) {
	for _, cfg := range []string{
		`{"navItem":{"expanded":true}}`,
		`{"navItem":{"icon":{"type":"link","src":"https://example.test/i.png"}}}`,
		`{"navItem":{"icon":{"type":"attachment","src":"/compose/namespace/1/page/2/attachment/3/original/i.png"}}}`,
		`{"navItem":{"icon":{"type":"library","src":"pi pi-table","style":{"hue":"teal"}}}}`,
		`{"navItem":{"icon":{"type":"library","src":"pi pi-file"}}}`,
	} {
		if _, err := parsePageConfig(cfg); err != nil {
			t.Errorf("config %s: unexpected error %v", cfg, err)
		}
	}

	for _, cfg := range []string{
		// The shape the tool description used to hand out, which the webapp
		// cannot draw.
		`{"navItem":{"icon":{"type":"library","src":"font-awesome://home"}}}`,
		`{"navItem":{"icon":{"type":"library","src":"pi pi-rocket"}}}`,
		`{"navItem":{"icon":{"type":"library","src":"pi pi-table","style":{"hue":"navy"}}}}`,
		`{"navItem":{"icon":{"type":"inline-svg","src":"<svg/>"}}}`,
	} {
		if _, err := parsePageConfig(cfg); err == nil {
			t.Errorf("config %s: expected it to be rejected, got no error", cfg)
		}
	}
}

// The tool documents naming a block by its blockID to change one thing about
// it ("Send xywh to move or resize a block, omit it to leave the block where it
// is"). A whole-block replace turns that into silent destruction: the block
// keeps its ID, loses its kind and options, and renders as "No block
// configured".
func TestMergePageBlocksKeepsFieldsTheRequestOmits(t *testing.T) {
	existing := cmpTypes.PageBlocks{{
		BlockID:     1,
		Kind:        "Content",
		Title:       "Before",
		Description: "a description",
		XYWH:        [4]int{0, 0, 24, 20},
		Options:     map[string]any{"body": "<p>original</p>"},
		Meta:        map[string]any{"customID": "keep-me"},
	}}

	incoming, sent, err := parsePageBlocks(`[{"blockID":"1","title":"After"}]`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	out, err := mergePageBlocks(existing, incoming, sent)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("got %d blocks, want 1", len(out))
	}

	got := out[0]
	if got.Title != "After" {
		t.Errorf("title: got %q, want %q", got.Title, "After")
	}
	if got.Kind != "Content" {
		t.Errorf("kind: got %q, want it kept as %q", got.Kind, "Content")
	}
	if got.Options["body"] != "<p>original</p>" {
		t.Errorf("options: got %v, want them kept", got.Options)
	}
	if got.Description != "a description" {
		t.Errorf("description: got %q, want it kept", got.Description)
	}
	if got.Meta["customID"] != "keep-me" {
		t.Errorf("meta: got %v, want it kept", got.Meta)
	}
	if got.XYWH != ([4]int{0, 0, 24, 20}) {
		t.Errorf("xywh: got %v, want it kept", got.XYWH)
	}
}

func TestMergePageBlocksOverwritesFieldsTheRequestSends(t *testing.T) {
	existing := cmpTypes.PageBlocks{{
		BlockID: 1,
		Kind:    "Content",
		Title:   "Before",
		Options: map[string]any{"body": "<p>original</p>"},
	}}

	incoming, sent, err := parsePageBlocks(
		`[{"blockID":"1","options":{"body":"<p>replaced</p>"}}]`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	out, err := mergePageBlocks(existing, incoming, sent)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if out[0].Options["body"] != "<p>replaced</p>" {
		t.Errorf("options: got %v, want them replaced", out[0].Options)
	}
	if out[0].Title != "Before" {
		t.Errorf("title: got %q, want it kept", out[0].Title)
	}
}

// An empty value the caller did send is a real value: clearing a title has to
// clear it, not read as an omission.
func TestMergePageBlocksAcceptsAnExplicitlyEmptyValue(t *testing.T) {
	existing := cmpTypes.PageBlocks{{BlockID: 1, Kind: "Content", Title: "Before"}}

	incoming, sent, err := parsePageBlocks(`[{"blockID":"1","title":""}]`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	out, err := mergePageBlocks(existing, incoming, sent)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if out[0].Title != "" {
		t.Errorf("title: got %q, want it cleared", out[0].Title)
	}
	if out[0].Kind != "Content" {
		t.Errorf("kind: got %q, want it kept", out[0].Kind)
	}
}

func TestMergePageBlocksAppendsBlocksWithoutAnID(t *testing.T) {
	existing := cmpTypes.PageBlocks{{BlockID: 1, Kind: "Content", Title: "One"}}

	incoming, sent, err := parsePageBlocks(`[{"kind":"Metric","title":"Two"}]`)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	out, err := mergePageBlocks(existing, incoming, sent)
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if len(out) != 2 || out[1].Kind != "Metric" || out[0].Kind != "Content" {
		t.Fatalf("got %+v, want the new block appended after the existing one", out)
	}
}

func TestPickPlacementLayoutTakesTheOnlyLayout(t *testing.T) {
	set := cmpTypes.PageLayoutSet{{ID: 7, Handle: "primary"}}

	l, err := pickPlacementLayout(set, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if l.ID != 7 {
		t.Errorf("got layout %d, want 7", l.ID)
	}
}

func TestPickPlacementLayoutRefusesToGuessBetweenSeveral(t *testing.T) {
	// Each layout is a deliberately different subset of the page's blocks, so
	// choosing one would hide the block in the others.
	set := cmpTypes.PageLayoutSet{
		{ID: 7, Handle: "primary"},
		{ID: 8, Handle: "closed"},
	}

	_, err := pickPlacementLayout(set, "")
	if err == nil {
		t.Fatal("expected a refusal, got none")
	}
	for _, want := range []string{"primary, closed", "pass 'layout'"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestPickPlacementLayoutResolvesByHandleAndID(t *testing.T) {
	set := cmpTypes.PageLayoutSet{
		{ID: 7, Handle: "primary"},
		{ID: 8, Handle: "closed"},
	}

	byHandle, err := pickPlacementLayout(set, "closed")
	if err != nil || byHandle.ID != 8 {
		t.Errorf("by handle: got %v, %v; want layout 8", byHandle, err)
	}

	byID, err := pickPlacementLayout(set, "7")
	if err != nil || byID.ID != 7 {
		t.Errorf("by id: got %v, %v; want layout 7", byID, err)
	}

	if _, err = pickPlacementLayout(set, "nope"); err == nil {
		t.Error("expected an unknown layout to be rejected")
	}
}

func TestWithNewBlocksPlacesOnlyBlocksNewToThePage(t *testing.T) {
	placed := cmpTypes.PageLayoutBlocks{{BlockID: 1, XYWH: [4]int{0, 0, 24, 20}}}
	blocks := cmpTypes.PageBlocks{
		{BlockID: 1, XYWH: [4]int{0, 0, 24, 20}},
		{BlockID: 2, XYWH: [4]int{0, 20, 24, 20}},
	}

	out, changed := withNewBlocks(placed, blocks, map[uint64]bool{1: true})
	if !changed || len(out) != 2 {
		t.Fatalf("got %d placements (changed=%v), want 2 and true", len(out), changed)
	}
	if out[1].BlockID != 2 || out[1].XYWH != [4]int{0, 20, 24, 20} {
		t.Errorf("got %v, want block 2 at [0 20 24 20]", out[1])
	}
}

func TestWithNewBlocksLeavesAnOptionsOnlyEditAlone(t *testing.T) {
	placed := cmpTypes.PageLayoutBlocks{{BlockID: 1, XYWH: [4]int{0, 0, 24, 20}}}
	blocks := cmpTypes.PageBlocks{{BlockID: 1, XYWH: [4]int{0, 0, 24, 20}}}

	if out, changed := withNewBlocks(placed, blocks, map[uint64]bool{1: true}); changed || len(out) != 1 {
		t.Errorf("got %d placements (changed=%v), want 1 and false", len(out), changed)
	}
}

func TestWithoutBlocksDropsRemovedPlacements(t *testing.T) {
	placed := cmpTypes.PageLayoutBlocks{{BlockID: 1}, {BlockID: 2}, {BlockID: 3}}

	kept, changed := withoutBlocks(placed, map[uint64]bool{2: true})
	if !changed || len(kept) != 2 || kept[0].BlockID != 1 || kept[1].BlockID != 3 {
		t.Errorf("got %v (changed=%v), want blocks 1 and 3", kept, changed)
	}

	if _, changed = withoutBlocks(placed, map[uint64]bool{9: true}); changed {
		t.Error("removing a block the layout does not place should change nothing")
	}
}
