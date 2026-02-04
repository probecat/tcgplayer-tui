package api

import (
	"fmt"
	"strings"
)

// Minimal helpers below reduce repeated query-building logic.
type CatalogAPI struct {
	client *Client
}

func NewCatalogAPI(client *Client) *CatalogAPI { return &CatalogAPI{client: client} }

// helper to add an int param when > 0
func addIntParam(params *[]string, key string, val int) {
	if val > 0 {
		*params = append(*params, fmt.Sprintf("%s=%d", key, val))
	}
}

func addBoolParam(params *[]string, key string, val bool) {
	if val {
		*params = append(*params, key+"=true")
	}
}

func withParams(base string, params []string) string {
	if len(params) == 0 {
		return base
	}
	return base + "?" + strings.Join(params, "&")
}

func (c *CatalogAPI) GetCategories(offset, limit int, sortOrder string, sortDesc bool) ([]byte, error) {
	params := []string{}
	addIntParam(&params, "offset", offset)
	addIntParam(&params, "limit", limit)
	if sortOrder != "" {
		params = append(params, fmt.Sprintf("sortOrder=%s", sortOrder))
	}
	addBoolParam(&params, "sortDesc", sortDesc)

	endpoint := withParams("catalog/categories", params)
	return c.client.Get(endpoint)
}

func (c *CatalogAPI) GetCategory(categoryID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/categories/%d", categoryID))
}

func (c *CatalogAPI) GetCategoryGroups(categoryID, offset, limit int) ([]byte, error) {
	params := []string{}
	addIntParam(&params, "offset", offset)
	addIntParam(&params, "limit", limit)

	endpoint := withParams(fmt.Sprintf("catalog/categories/%d/groups", categoryID), params)
	return c.client.Get(endpoint)
}

type SearchRequest struct {
	Sort    string         `json:"sort,omitempty"`
	Limit   int            `json:"limit,omitempty"`
	Offset  int            `json:"offset,omitempty"`
	Filters []SearchFilter `json:"filters,omitempty"`
}

type SearchFilter struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
}

func (c *CatalogAPI) SearchCategory(categoryID int, searchReq SearchRequest) ([]byte, error) {
	return c.client.Post(fmt.Sprintf("catalog/categories/%d/search", categoryID), searchReq)
}

func (c *CatalogAPI) GetCategorySearchManifest(categoryID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/categories/%d/search/manifest", categoryID))
}

func (c *CatalogAPI) GetCategoryConditions(categoryID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/categories/%d/conditions", categoryID))
}

func (c *CatalogAPI) GetCategoryPrintings(categoryID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/categories/%d/printings", categoryID))
}

func (c *CatalogAPI) GetCategoryRarities(categoryID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/categories/%d/rarities", categoryID))
}

func (c *CatalogAPI) GetCategoryLanguages(categoryID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/categories/%d/languages", categoryID))
}

func (c *CatalogAPI) GetCategoryMedia(categoryID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/categories/%d/media", categoryID))
}

func (c *CatalogAPI) GetGroups(offset, limit, categoryID int) ([]byte, error) {
	params := []string{}
	addIntParam(&params, "offset", offset)
	addIntParam(&params, "limit", limit)
	addIntParam(&params, "categoryId", categoryID)

	endpoint := withParams("catalog/groups", params)
	return c.client.Get(endpoint)
}

func (c *CatalogAPI) GetGroup(groupID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/groups/%d", groupID))
}

func (c *CatalogAPI) GetGroupMedia(groupID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/groups/%d/media", groupID))
}

func (c *CatalogAPI) GetProducts(productIDs string, offset, limit int, includeSkus bool) ([]byte, error) {
	params := []string{}
	addIntParam(&params, "offset", offset)
	addIntParam(&params, "limit", limit)
	addBoolParam(&params, "includeSkus", includeSkus)

	endpoint := withParams(fmt.Sprintf("catalog/products/%s", productIDs), params)
	return c.client.Get(endpoint)
}

func (c *CatalogAPI) GetProduct(productID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/products/%d", productID))
}

func (c *CatalogAPI) GetProductByGTIN(gtin string) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/products/gtin/%s", gtin))
}

func (c *CatalogAPI) GetProductMedia(productID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/products/%d/media", productID))
}

func (c *CatalogAPI) GetSKUsByProductID(productID int) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/products/%d/skus", productID))
}

func (c *CatalogAPI) GetProductsAlsoPurchased(productID, limit int) ([]byte, error) {
	params := []string{}
	addIntParam(&params, "limit", limit)

	endpoint := withParams(fmt.Sprintf("catalog/products/%d/productsalsopurchased", productID), params)
	return c.client.Get(endpoint)
}

func (c *CatalogAPI) GetSKUs(skuIDs string) ([]byte, error) {
	return c.client.Get(fmt.Sprintf("catalog/skus/%s", skuIDs))
}

func (c *CatalogAPI) GetConditions() ([]byte, error) {
	return c.client.Get("catalog/conditions")
}
