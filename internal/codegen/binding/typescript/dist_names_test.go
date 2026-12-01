package typescript_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yorun.ai/skel/api"
)

func TestDistNameConflictsReportSourceDeclarations(t *testing.T) {
	const service = "api service SaleApiService { auth optional for BuyerActor "
	for _, test := range []struct{ name, declarations, want, first, second string }{
		{"data and enum", "pub data OrderID {}\npub enum OrderId { ITEM }", "OrderId", "shop.OrderID", "shop.OrderId"},
		{"services", "api service SKUApiService { auth optional for BuyerActor method a {} }\napi service SkuApiService { auth optional for BuyerActor method b {} }", "SkuApiServiceSpec", "shop.SKUApiService", "shop.SkuApiService"},
		{"methods", service + "method getURL {} method getUrl {} }", "getUrl", ".getURL", ".getUrl"},
		{"arguments", service + "method find { input { itemURL: string itemUrl: string } } }", "itemUrl", ".itemURL", ".itemUrl"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "domain shop\npub actor BuyerActor {}\n" + test.declarations
			parsed, err := api.Parse(api.Input{SkelIn: "shop.skel", Sources: map[string][]byte{"shop.skel": []byte(source)}})
			if err != nil {
				t.Fatal(err)
			}
			option := api.TypeScriptOption{ApiOnly: true, Out: t.TempDir()}
			if err := api.GenerateTypeScript(parsed.Domain, option); err != nil {
				t.Fatalf("source mode must keep its existing behavior: %v", err)
			}
			option.AsModule = true
			option.Module = "@test/shop"
			err = api.GenerateTypeScript(parsed.Domain, option)
			if err == nil || !strings.Contains(err.Error(), test.want) || !strings.Contains(err.Error(), test.first) || !strings.Contains(err.Error(), test.second) || strings.Count(err.Error(), "shop.skel:") != 2 {
				t.Fatalf("expected both source locations, spellings and the generated name %s; got %v", test.want, err)
			}
			if _, err := os.Stat(filepath.Join(option.Out, "dist")); !os.IsNotExist(err) {
				t.Fatalf("failed generation changed the output: %v", err)
			}
		})
	}
}

func TestDistNameChecksRespectSelectedSurfaceAndNamespaces(t *testing.T) {
	source := `domain shop
import other
pub actor BuyerActor {}
pub actor AdminActor {}
pub data SaleApiServiceSpec { customerURL: string customerUrl: string }
pub data Payload { remote: other.Payload }
api service SaleApiService { auth optional for BuyerActor method read { output Payload } }
api service DeskApiService { auth optional for AdminActor method getURL {} method getUrl {} }
`
	input := api.Input{SkelIn: "shop.skel", SkelImports: map[string]string{"other": "other.skel"}, Sources: map[string][]byte{
		"shop.skel":  []byte(source),
		"other.skel": []byte("domain other\npub data Payload { value: string }"),
	}}
	parsed, err := api.Parse(input)
	if err != nil {
		t.Fatal(err)
	}
	option := api.TypeScriptOption{ApiOnly: true, AsModule: true, Module: "@test/shop", Out: t.TempDir(), ApiFilter: api.ApiFilter{Actors: []string{"shop.BuyerActor"}}}
	if err := api.GenerateTypeScript(parsed.Domain, option); err != nil {
		t.Fatalf("unselected service, distinct type/value namespaces and non-wire fields must be allowed: %v", err)
	}
}
