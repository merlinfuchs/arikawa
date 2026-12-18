package discord

import (
	"reflect"
	"testing"

	"github.com/diamondburned/arikawa/v3/utils/json"
	"github.com/diamondburned/arikawa/v3/utils/json/option"
)

func TestCollapsibleAndOverflowMenuRoundTrip(t *testing.T) {
	want := TopLevelComponents{
		&CollapsibleComponent{Items: []CollapsibleItem{{
			Label:       "Rules",
			Description: "Read these first",
			Expanded:    true,
			Components: []Component{
				&TextDisplayComponent{Content: "Be nice"},
				&ActionRowComponent{
					&ButtonComponent{Style: SecondaryButtonStyle(), Label: "OK", CustomID: "ok"},
					&OverflowMenuComponent{Groups: []OverflowMenuGroup{{
						Label: "More",
						Components: []MenuActionItemComponent{
							{Style: MenuActionItemStyleDanger, Label: "Delete", CustomID: "delete"},
							{Style: MenuActionItemStyleLink, Label: "Docs", URL: "https://example.com"},
						},
					}}},
				},
			},
		}}},
		&SectionComponent{
			Components: []Component{&TextDisplayComponent{Content: "Hi"}},
			Accessory: &OverflowMenuComponent{Groups: []OverflowMenuGroup{{
				Components: []MenuActionItemComponent{{Style: MenuActionItemStyleDefault, Label: "Edit", CustomID: "edit"}},
			}}},
		},
		&SectionComponent{
			Components: []Component{&TextDisplayComponent{Content: "Small"}},
			Accessory:  &ThumbnailComponent{Media: UnfurledMediaitem{URL: "https://example.com/a.png"}, Size: ThumbnailSizeSmall},
		},
	}

	b, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}

	var got TopLevelComponents
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal %s: %v", b, err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip %s:\ngot  %#v\nwant %#v", b, got, want)
	}
}

func TestColorPickerJSON(t *testing.T) {
	color := Color(0x5865F2)
	b, err := json.Marshal(&LabelComponent{
		Label:     "Color",
		Component: &ColorPickerComponent{CustomID: "color", Required: option.False, Default: &color},
	})
	if err != nil {
		t.Fatal(err)
	}

	const want = `{"type":18,"label":"Color","component":{"type":28,"custom_id":"color","required":false,"default":5793266}}`
	if string(b) != want {
		t.Errorf("got %s, want %s", b, want)
	}

	var submitted ModalInteraction
	if err := json.Unmarshal([]byte(`{"custom_id":"modal","components":[{"type":18,"component":{"type":28,"custom_id":"color","value":16711680}}]}`), &submitted); err != nil {
		t.Fatal(err)
	}

	picker, ok := submitted.Components[0].(*LabelComponent).Component.(*ColorPickerComponent)
	if !ok || picker.Value == nil || *picker.Value != 0xFF0000 {
		t.Errorf("unexpected picker %#v", submitted.Components[0])
	}
}
