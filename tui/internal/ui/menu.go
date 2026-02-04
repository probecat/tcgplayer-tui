package ui

import (
	"strconv"

	"github.com/user/tcgplayer-tui/internal/api"
)

// SettingsAction represents a settings command (typed instead of bare strings).
type SettingsAction string

const (
	SettingsViewToken    SettingsAction = "view_token"
	SettingsRefreshToken SettingsAction = "refresh_token"
	SettingsClearToken   SettingsAction = "clear_token"
)

func getMainMenu() Menu {
	return Menu{
		Title:  "Main Menu",
		Screen: ScreenMainMenu,
		Items: []MenuItem{
			{
				Label: "📚 Catalog",
				Action: MenuAction{
					Type:   ActionSubmenu,
					Target: getCatalogMenu(),
				},
			},
			{
				Label: "💰 Pricing",
				Action: MenuAction{
					Type:   ActionSubmenu,
					Target: getPricingMenu(),
				},
			},
			{
				Label: "⚙️  Settings",
				Action: MenuAction{
					Type:   ActionSubmenu,
					Target: getSettingsMenu(),
				},
			},
			{
				Label: "Quit",
				Action: MenuAction{
					Type: ActionQuit,
				},
			},
		},
	}
}

func getCatalogMenu() Menu {
	return Menu{
		Title:  "Catalog",
		Screen: ScreenCatalogMenu,
		Items: []MenuItem{
			{
				Label: "List All Categories",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoriesCall(),
				},
			},
			{
				Label: "Get Category Details",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoryCall(),
				},
			},
			{
				Label: "List All Category Groups",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoryGroupsCall(),
				},
			},
			{
				Label: "List All Category Conditions",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoryConditionsCall(),
				},
			},
			{
				Label: "List All Category Printings",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoryPrintingsCall(),
				},
			},
			{
				Label: "List All Category Rarities",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoryRaritiesCall(),
				},
			},
			{
				Label: "List All Category Languages",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoryLanguagesCall(),
				},
			},
			{
				Label: "List All Category Media",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategoryMediaCall(),
				},
			},
			{
				Label: "Search Category Products",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: searchCategoryCall(),
				},
			},
			{
				Label: "Get Category Search Manifest",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getCategorySearchManifestCall(),
				},
			},
			{
				Label: "List All Groups Details",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getGroupsCall(),
				},
			},
			{
				Label: "Get Group Details",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getGroupCall(),
				},
			},
			{
				Label: "List All Group Media",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getGroupMediaCall(),
				},
			},
			{
				Label: "List All Products",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductsCall(),
				},
			},
			{
				Label: "Get Product Details",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductCall(),
				},
			},
			{
				Label: "Get Product Details By GTIN",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductByGTINCall(),
				},
			},
			{
				Label: "List All Product Media Types",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductMediaCall(),
				},
			},
			{
				Label: "List Product SKUs",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductSKUsCall(),
				},
			},
			{
				Label: "List Related Products",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductsAlsoPurchasedCall(),
				},
			},
			{
				Label: "Get SKU details",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getSKUsCall(),
				},
			},
			{
				Label: "List Conditions",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getConditionsCall(),
				},
			},
		},
	}
}

func getPricingMenu() Menu {
	return Menu{
		Title:  "Pricing",
		Screen: ScreenPricingMenu,
		Items: []MenuItem{
			{
				Label: "List Product Market Prices",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductPricesCall(),
				},
			},
			{
				Label: "List Product Prices by Group",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getGroupPricesCall(),
				},
			},
			{
				Label: "List SKU Market Prices",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductConditionPricesCall(),
				},
			},
			{
				Label: "Get Market Price by SKU",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getMarketPriceCall(),
				},
			},
			{
				Label: "List Product Buylist Prices",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductBuylistPricesCall(),
				},
			},
			{
				Label: "List SKU Buylist Prices",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getProductConditionBuylistPricesCall(),
				},
			},
			{
				Label: "List Product Buylist Prices by Group",
				Action: MenuAction{
					Type:   ActionAPICall,
					Target: getGroupBuylistPricesCall(),
				},
			},
		},
	}
}

func getSettingsMenu() Menu {
	return Menu{
		Title:  "Settings",
		Screen: ScreenSettingsMenu,
		Items: []MenuItem{
			{
				Label: "View Token Status",
				Action: MenuAction{
					Type:   ActionSettings,
					Target: SettingsViewToken,
				},
			},
			{
				Label: "Refresh Token",
				Action: MenuAction{
					Type:   ActionSettings,
					Target: SettingsRefreshToken,
				},
			},
			{
				Label: "Clear Cached Token",
				Action: MenuAction{
					Type:   ActionSettings,
					Target: SettingsClearToken,
				},
			},
		},
	}
}

// Catalog API Calls

func getCategoriesCall() APICall {
	return APICall{
		Name:        "List All Categories",
		Description: "Get a paged list of all categories",
		Params: []Param{
			{Name: "offset", Label: "Offset", Placeholder: "0", Default: "0", Help: "Number of items to skip"},
			{Name: "limit", Label: "Limit", Placeholder: "10", Default: "10", Help: "Maximum items to return"},
			{Name: "sortOrder", Label: "Sort Order", Placeholder: "categoryId", Default: "categoryId"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			offset, _ := strconv.Atoi(params["offset"])
			limit, _ := strconv.Atoi(params["limit"])
			return m.catalogAPI.GetCategories(offset, limit, params["sortOrder"], false)
		},
	}
}

func getCategoryCall() APICall {
	return APICall{
		Name:        "Get Category Details",
		Description: "Get details for a specific category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true, Help: "The category ID (e.g., 1 for Magic)"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			return m.catalogAPI.GetCategory(categoryID)
		},
	}
}

func getCategoryGroupsCall() APICall {
	return APICall{
		Name:        "Get Category Groups",
		Description: "Get groups/sets for a category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
			{Name: "offset", Label: "Offset", Placeholder: "0", Default: "0"},
			{Name: "limit", Label: "Limit", Placeholder: "10", Default: "10"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			offset, _ := strconv.Atoi(params["offset"])
			limit, _ := strconv.Atoi(params["limit"])
			return m.catalogAPI.GetCategoryGroups(categoryID, offset, limit)
		},
	}
}

func getCategoryConditionsCall() APICall {
	return APICall{
		Name:        "Get Category Conditions",
		Description: "Get available conditions for a category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			return m.catalogAPI.GetCategoryConditions(categoryID)
		},
	}
}

func getCategoryPrintingsCall() APICall {
	return APICall{
		Name:        "Get Category Printings",
		Description: "Get available printings for a category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			return m.catalogAPI.GetCategoryPrintings(categoryID)
		},
	}
}

func getCategoryRaritiesCall() APICall {
	return APICall{
		Name:        "Get Category Rarities",
		Description: "Get available rarities for a category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			return m.catalogAPI.GetCategoryRarities(categoryID)
		},
	}
}

func getCategoryLanguagesCall() APICall {
	return APICall{
		Name:        "Get Category Languages",
		Description: "Get available languages for a category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			return m.catalogAPI.GetCategoryLanguages(categoryID)
		},
	}
}

func getCategoryMediaCall() APICall {
	return APICall{
		Name:        "Get Category Media",
		Description: "Get media/images for a category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			return m.catalogAPI.GetCategoryMedia(categoryID)
		},
	}
}

func searchCategoryCall() APICall {
	return APICall{
		Name:        "Search Category",
		Description: "Search for products within a category (simplified - use manifest for advanced filters)",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
			{Name: "limit", Label: "Limit", Placeholder: "10", Default: "10"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			limit, _ := strconv.Atoi(params["limit"])
			searchReq := api.SearchRequest{
				Limit:  limit,
				Offset: 0,
			}
			return m.catalogAPI.SearchCategory(categoryID, searchReq)
		},
	}
}

func getCategorySearchManifestCall() APICall {
	return APICall{
		Name:        "Get Category Search Manifest",
		Description: "Get available search filters and sorting options for a category",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			return m.catalogAPI.GetCategorySearchManifest(categoryID)
		},
	}
}

func getGroupsCall() APICall {
	return APICall{
		Name:        "List Groups",
		Description: "Get a list of groups/sets",
		Params: []Param{
			{Name: "categoryId", Label: "Category ID (optional)", Placeholder: "0", Default: "0", Help: "Filter by category (0 for all)"},
			{Name: "offset", Label: "Offset", Placeholder: "0", Default: "0"},
			{Name: "limit", Label: "Limit", Placeholder: "10", Default: "10"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			categoryID, _ := strconv.Atoi(params["categoryId"])
			offset, _ := strconv.Atoi(params["offset"])
			limit, _ := strconv.Atoi(params["limit"])
			return m.catalogAPI.GetGroups(offset, limit, categoryID)
		},
	}
}

func getGroupCall() APICall {
	return APICall{
		Name:        "Get Group Details",
		Description: "Get details for a specific group/set",
		Params: []Param{
			{Name: "groupId", Label: "Group ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			groupID, _ := strconv.Atoi(params["groupId"])
			return m.catalogAPI.GetGroup(groupID)
		},
	}
}

func getGroupMediaCall() APICall {
	return APICall{
		Name:        "Get Group Media",
		Description: "Get media/images for a group",
		Params: []Param{
			{Name: "groupId", Label: "Group ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			groupID, _ := strconv.Atoi(params["groupId"])
			return m.catalogAPI.GetGroupMedia(groupID)
		},
	}
}

func getProductsCall() APICall {
	return APICall{
		Name:        "Get Products",
		Description: "Get products by comma-separated IDs",
		Params: []Param{
			{Name: "productIds", Label: "Product IDs", Placeholder: "127425,127428", Required: true, Help: "Comma-separated list of product IDs"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.catalogAPI.GetProducts(params["productIds"], 0, 0, false)
		},
	}
}

func getProductCall() APICall {
	return APICall{
		Name:        "Get Product Details",
		Description: "Get details for a specific product",
		Params: []Param{
			{Name: "productId", Label: "Product ID", Placeholder: "127425", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			productID, _ := strconv.Atoi(params["productId"])
			return m.catalogAPI.GetProduct(productID)
		},
	}
}

func getProductByGTINCall() APICall {
	return APICall{
		Name:        "Get Product by GTIN",
		Description: "Get product by GTIN/barcode",
		Params: []Param{
			{Name: "gtin", Label: "GTIN", Placeholder: "123456789", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.catalogAPI.GetProductByGTIN(params["gtin"])
		},
	}
}

func getProductMediaCall() APICall {
	return APICall{
		Name:        "Get Product Media",
		Description: "Get media/images for a product",
		Params: []Param{
			{Name: "productId", Label: "Product ID", Placeholder: "127425", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			productID, _ := strconv.Atoi(params["productId"])
			return m.catalogAPI.GetProductMedia(productID)
		},
	}
}

func getProductSKUsCall() APICall {
	return APICall{
		Name:        "Get Product SKUs",
		Description: "Get SKUs for a product",
		Params: []Param{
			{Name: "productId", Label: "Product ID", Placeholder: "127425", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			productID, _ := strconv.Atoi(params["productId"])
			return m.catalogAPI.GetSKUsByProductID(productID)
		},
	}
}

func getProductsAlsoPurchasedCall() APICall {
	return APICall{
		Name:        "Get Products Also Purchased",
		Description: "Get products also purchased with this product",
		Params: []Param{
			{Name: "productId", Label: "Product ID", Placeholder: "127425", Required: true},
			{Name: "limit", Label: "Limit", Placeholder: "10", Default: "10"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			productID, _ := strconv.Atoi(params["productId"])
			limit, _ := strconv.Atoi(params["limit"])
			return m.catalogAPI.GetProductsAlsoPurchased(productID, limit)
		},
	}
}

func getSKUsCall() APICall {
	return APICall{
		Name:        "Get SKUs",
		Description: "Get SKUs by comma-separated IDs",
		Params: []Param{
			{Name: "skuIds", Label: "SKU IDs", Placeholder: "1,2,3", Required: true, Help: "Comma-separated list of SKU IDs"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.catalogAPI.GetSKUs(params["skuIds"])
		},
	}
}

func getConditionsCall() APICall {
	return APICall{
		Name:        "Get All Conditions",
		Description: "Get all available conditions",
		Params:      []Param{},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.catalogAPI.GetConditions()
		},
	}
}

// Pricing API Calls

func getProductPricesCall() APICall {
	return APICall{
		Name:        "Get Product Prices",
		Description: "Get market prices for products",
		Params: []Param{
			{Name: "productIds", Label: "Product IDs", Placeholder: "127425,127428", Required: true, Help: "Comma-separated list of product IDs"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.pricingAPI.GetProductPrices(params["productIds"])
		},
	}
}

func getGroupPricesCall() APICall {
	return APICall{
		Name:        "Get Group Prices",
		Description: "Get market prices for a group",
		Params: []Param{
			{Name: "groupId", Label: "Group ID", Placeholder: "2324", Required: true, Help: "Single group ID"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			groupID, _ := strconv.Atoi(params["groupId"])
			return m.pricingAPI.GetGroupPrices(groupID)
		},
	}
}

func getProductConditionPricesCall() APICall {
	return APICall{
		Name:        "Get Product Condition Prices",
		Description: "Get prices for product SKUs",
		Params: []Param{
			{Name: "skuIds", Label: "SKU IDs", Placeholder: "2883545,1260372", Required: true, Help: "Comma-separated list of SKU IDs"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.pricingAPI.GetProductConditionPrices(params["skuIds"])
		},
	}
}

func getMarketPriceCall() APICall {
	return APICall{
		Name:        "Get Market Price by Product Condition ID",
		Description: "Get market price for a specific product condition",
		Params: []Param{
			{Name: "productConditionId", Label: "Product Condition ID", Placeholder: "1", Required: true},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			productConditionID, _ := strconv.Atoi(params["productConditionId"])
			return m.pricingAPI.GetMarketPriceByProductConditionID(productConditionID)
		},
	}
}

func getProductBuylistPricesCall() APICall {
	return APICall{
		Name:        "Get Product Buylist Prices",
		Description: "Get buylist prices for products",
		Params: []Param{
			{Name: "productIds", Label: "Product IDs", Placeholder: "127425,127428", Required: true, Help: "Comma-separated list"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.pricingAPI.GetProductBuylistPrices(params["productIds"])
		},
	}
}

func getProductConditionBuylistPricesCall() APICall {
	return APICall{
		Name:        "Get Product Condition Buylist Prices",
		Description: "Get buylist prices for SKUs",
		Params: []Param{
			{Name: "skuIds", Label: "SKU IDs", Placeholder: "382537,382827", Required: true, Help: "Comma-separated list of SKU IDs"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			return m.pricingAPI.GetProductConditionBuylistPrices(params["skuIds"])
		},
	}
}

func getGroupBuylistPricesCall() APICall {
	return APICall{
		Name:        "Get Group Buylist Prices",
		Description: "Get buylist prices for a group",
		Params: []Param{
			{Name: "groupId", Label: "Group ID", Placeholder: "2324", Required: true, Help: "Single group ID"},
		},
		Execute: func(m *Model, params map[string]string) ([]byte, error) {
			groupID, _ := strconv.Atoi(params["groupId"])
			return m.pricingAPI.GetGroupBuylistPrices(groupID)
		},
	}
}
