package types

import (
	"encoding/json"
	"github.com/crusttech/human/server/pkg/projectaccess"
	"strconv"
	"strings"

	"github.com/modern-go/reflect2"

	"github.com/crusttech/human/server/pkg/filter"
	labelTypes "github.com/crusttech/human/server/pkg/label/types"
	"github.com/crusttech/human/server/pkg/locale"
	"github.com/spf13/cast"
)

type (
	// Page is the resource struct; it is generated into page.gen.go.

	PageBlocks []PageBlock

	PageFilter struct {
		TenantID    uint64   `json:"tenantID,string,omitempty"`
		ProjectID   uint64   `json:"projectID,string,omitempty"`
		NamespaceID uint64   `json:"namespaceID,string"`
		PageID      []string `json:"pageID,string"`
		ParentID    uint64   `json:"parentID,string,omitempty"`
		ModuleID    uint64   `json:"moduleID,string,omitempty"`
		Root        bool     `json:"root,omitempty"`
		Handle      string   `json:"handle"`
		Title       string   `json:"title"`
		Query       string   `json:"query"`

		LabeledIDs []uint64                         `json:"-"`
		Labels     map[string]labelTypes.LabelValue `json:"labels,omitempty"`

		Deleted filter.State `json:"deleted"`

		// Check fn is called by store backend for each resource found function can
		// modify the resource and return false if store should not return it
		//
		// Store then loads additional resources to satisfy the paging parameters
		Check func(*Page) (bool, error) `json:"-"`

		// Standard helpers for paging and sorting
		filter.Sorting
		filter.Paging
	}
)

const (
	PageChildrenOnDeleteAbort   PageChildrenDeleteStrategy = "abort"
	PageChildrenOnDeleteForce   PageChildrenDeleteStrategy = "force"
	PageChildrenOnDeleteRebase  PageChildrenDeleteStrategy = "rebase"
	PageChildrenOnDeleteCascade PageChildrenDeleteStrategy = "cascade"
)

// Dict exposes page attributes for RBAC contextual role evaluation.
func (p Page) Dict() map[string]interface{} {
	return projectaccess.Dict(projectaccess.InNamespace(p.ProjectID, p.NamespaceID), map[string]interface{}{
		"ID":             p.ID,
		"pageID":         p.ID,
		"selfID":         p.SelfID,
		"namespaceID":    p.NamespaceID,
		"moduleID":       p.ModuleID,
		"handle":         p.Handle,
		"createdAt":      p.CreatedAt,
		"createdByAgent": p.CreatedByAgent,
		"updatedAt":      p.UpdatedAt,
		"deletedAt":      p.DeletedAt,
	})
}

func (p *Page) decodeTranslations(tt locale.ResourceTranslationIndex) {
	var aux *locale.ResourceTranslation

	for i, block := range p.Blocks {
		blockID := locale.ContentID(block.BlockID, i)
		rpl := strings.NewReplacer(
			"{{blockID}}", strconv.FormatUint(blockID, 10),
		)

		// - generic page block stuff
		if aux = tt.FindByKey(rpl.Replace(LocaleKeyPagePageBlockBlockIDTitle.Path)); aux != nil {
			p.Blocks[i].Title = aux.Msg
		}
		if aux = tt.FindByKey(rpl.Replace(LocaleKeyPagePageBlockBlockIDDescription.Path)); aux != nil {
			p.Blocks[i].Description = aux.Msg
		}

		// - automation page block stuff
		switch block.Kind {
		case "Automation":
			bb, _ := block.Options["buttons"].([]interface{})
			p.decodeRecordListButtons(tt, bb, blockID)

		case "RecordList":
			bb, _ := block.Options["selectionButtons"].([]interface{})
			p.decodeRecordListButtons(tt, bb, blockID)

		case "Content":
			if aux = tt.FindByKey(rpl.Replace(LocaleKeyPagePageBlockBlockIDContentBody.Path)); aux != nil {
				block.Options["body"] = aux.Msg
			}
		}
	}
}

func (p *Page) decodeRecordListButtons(tt locale.ResourceTranslationIndex, bb []interface{}, blockID uint64) {
	var aux *locale.ResourceTranslation

	for j, auxBtn := range bb {
		btn := auxBtn.(map[string]interface{})

		buttonID := uint64(0)
		if aux, ok := btn["buttonID"]; ok {
			buttonID = cast.ToUint64(aux)
		}
		buttonID = locale.ContentID(buttonID, j)

		rpl := strings.NewReplacer(
			"{{blockID}}", strconv.FormatUint(blockID, 10),
			"{{buttonID}}", strconv.FormatUint(buttonID, 10),
		)

		if aux = tt.FindByKey(rpl.Replace(LocaleKeyPagePageBlockBlockIDButtonButtonIDLabel.Path)); aux != nil {
			btn["label"] = aux.Msg
		}
	}
}

func (p *Page) encodeTranslations() (out locale.ResourceTranslationSet) {
	out = make(locale.ResourceTranslationSet, 0, 12)

	// Button translations don't need to happen here as we don't do anything with buttons at the moment
	// @todo when we add custom buttons this should change

	// Page blocks
	for i, block := range p.Blocks {
		blockID := locale.ContentID(block.BlockID, i)
		rpl := strings.NewReplacer(
			"{{blockID}}", strconv.FormatUint(uint64(blockID), 10),
		)

		// - generic page block stuff
		out = append(out, &locale.ResourceTranslation{
			Resource: p.ResourceTranslation(),
			Key:      rpl.Replace(LocaleKeyPagePageBlockBlockIDTitle.Path),
			Msg:      block.Title,
		})

		out = append(out, &locale.ResourceTranslation{
			Resource: p.ResourceTranslation(),
			Key:      rpl.Replace(LocaleKeyPagePageBlockBlockIDDescription.Path),
			Msg:      block.Description,
		})

		// - automation page block stuff

		switch block.Kind {
		case "Automation":
			bb, _ := block.Options["buttons"].([]interface{})
			out = append(out, p.encodeRecordListButtons(bb, blockID)...)

		case "RecordList":
			bb, _ := block.Options["selectionButtons"].([]interface{})
			out = append(out, p.encodeRecordListButtons(bb, blockID)...)

		case "Content":
			body, _ := block.Options["body"].(string)
			out = append(out, &locale.ResourceTranslation{
				Resource: p.ResourceTranslation(),
				Key:      rpl.Replace(LocaleKeyPagePageBlockBlockIDContentBody.Path),
				Msg:      body,
			})
		}
	}

	return
}

func (p *Page) encodeRecordListButtons(bb []interface{}, blockID uint64) (out locale.ResourceTranslationSet) {
	for j, auxBtn := range bb {
		btn := auxBtn.(map[string]interface{})

		if _, ok := btn["label"]; !ok {
			continue
		}

		buttonID := uint64(0)
		if aux, ok := btn["buttonID"]; ok {
			buttonID = cast.ToUint64(aux)
		}
		buttonID = locale.ContentID(buttonID, j)

		rpl := strings.NewReplacer(
			"{{blockID}}", strconv.FormatUint(blockID, 10),
			"{{buttonID}}", strconv.FormatUint(buttonID, 10),
		)

		out = append(out, &locale.ResourceTranslation{
			Resource: p.ResourceTranslation(),
			Key:      rpl.Replace(LocaleKeyPagePageBlockBlockIDButtonButtonIDLabel.Path),
			Msg:      btn["label"].(string),
		})

	}

	return
}

func (p *Page) setValue(name string, pos uint, value any) (err error) {
	pp := strings.Split(name, ".")
	switch pp[0] {
	case "Blocks":
		return p.Blocks[cast.ToUint(pp[1])].setValue(strings.Join(pp[2:], "."), pos, value)
	}

	return
}

func (p *Page) Prune(rt string) {
	for i := len(p.Blocks) - 1; i >= 0; i-- {
		b := p.Blocks[i]

		switch b.Kind {
		// Implement the rest when support is needed
		case "Automation":
			if rt != "corteza::automation:workflow" {
				continue
			}

			p.removeBlock(i)
		}
	}
}

// Page block utilities
func (p *Page) removeBlock(i int) {
	// do the swap remove thing
	p.Blocks[i] = p.Blocks[len(p.Blocks)-1]
	p.Blocks = p.Blocks[:len(p.Blocks)-1]
}

func (b *PageBlock) setValue(name string, pos uint, value any) (err error) {
	pp := strings.Split(name, ".")

	switch pp[0] {
	case "Options":
		return b.setOptionValue(pp[1:], pos, value)
	}

	return
}

func (b *PageBlock) setOptionValue(path []string, pos uint, value any) (err error) {
	setProgressValue := func(k string) {
		v := make(map[string]any)
		if !reflect2.IsNil(b.Options[k]) {
			v = b.Options[k].(map[string]any)
		}

		v["moduleID"] = cast.ToString(value)
		b.Options[k] = v
	}

	switch path[0] {
	case "feeds":
		// Get the feed on the correct index in the correct type
		feed := (b.Options["feeds"].([]any))[cast.ToInt(path[1])].(map[string]any)

		// Getthe feed options in the correct type
		options := feed["options"].(map[string]any)

		// Set the value
		options["moduleID"] = cast.ToString(value)

	case "metrics":
		// Get the metric on the correct index in the correct type
		metric := (b.Options["metrics"].([]any))[cast.ToInt(path[1])].(map[string]any)

		metric["moduleID"] = cast.ToString(value)

	case "minValue":
		setProgressValue("minValue")

	case "maxValue":
		setProgressValue("maxValue")

	case "value":
		setProgressValue("value")

	case "moduleID", "ModuleID":
		b.Options["moduleID"] = cast.ToString(value)

	case "chartID", "ChartID":
		b.Options["chartID"] = cast.ToString(value)

	case "applicationID", "ApplicationID":
		b.Options["applicationID"] = cast.ToString(value)
		delete(b.Options, "application")

	case "referenceModuleID", "ReferenceModuleID":
		b.Options["referenceModuleID"] = cast.ToString(value)

	case "buttons", "selectionButtons":
		switch path[2] {
		case "workflowID", "WorkflowID":
			button := (b.Options[path[0]].([]any))[cast.ToInt(path[1])].(map[string]interface{})
			button["workflowID"] = cast.ToString(value)
			delete(button, "workflow")
		}

	case "navigationItems":
		items, _ := b.Options["navigationItems"].([]any)
		if len(path) < 3 {
			return
		}
		i := cast.ToInt(path[1])
		if i >= len(items) {
			return
		}
		it, _ := items[i].(map[string]any)
		opt, _ := it["options"].(map[string]any)
		item, _ := opt["item"].(map[string]any)
		if item == nil {
			return
		}

		switch path[2] {
		case "PageID":
			item["pageID"] = cast.ToString(value)
		case "PageLayoutID":
			item["pageLayoutID"] = cast.ToString(value)
		case "ModuleID":
			item["moduleID"] = cast.ToString(value)
		}
	}

	return
}

// FindByHandle finds page by it's handle
func (set PageSet) FindByHandle(handle string) *Page {
	for i := range set {
		if set[i].Handle == handle {
			return set[i]
		}
	}

	return nil
}

// Helper to extract old encoding to new one
func (b *PageBlock) UnmarshalJSON(data []byte) (err error) {
	type internalPageBlock PageBlock
	i := struct {
		internalPageBlock
		X      int `json:"x,omitempty"`
		Y      int `json:"y,omitempty"`
		Width  int `json:"width,omitempty"`
		Height int `json:"height,omitempty"`
	}{}

	if err = json.Unmarshal(data, &i); err != nil {
		return
	}

	*b = PageBlock(i.internalPageBlock)
	if i.XYWH[0]+i.XYWH[1]+i.XYWH[2]+i.XYWH[3] > 0 {
		return nil
	}

	if i.X+i.Y+i.Width+i.Height > 0 {
		// Cast old x,y,w,h structure to this:
		b.XYWH = [4]int{i.X, i.Y, i.Width, i.Height}
	}

	return nil
}

func (set PageSet) FindByParent(parentID uint64) (out PageSet) {
	out = PageSet{}
	for i := range set {
		if set[i].SelfID == parentID {
			out = append(out, set[i])
		}
	}

	return
}

// RecursiveWalk through all child pages
func (set PageSet) RecursiveWalk(parent *Page, fn func(c *Page, parent *Page) error) (err error) {
	if parent == nil {
		return
	}

	for _, page := range set {
		if page.SelfID != parent.ID {
			continue
		}

		if err = fn(page, parent); err != nil {
			return
		}

		if err = set.RecursiveWalk(page, fn); err != nil {
			return
		}
	}

	return
}
