package api

import (
	"fmt"
)

type PricingAPI struct {
	client *Client
}

func NewPricingAPI(client *Client) *PricingAPI {
	return &PricingAPI{client: client}
}

func (p *PricingAPI) GetProductPrices(productIDs string) ([]byte, error) {
	return p.client.Get(fmt.Sprintf("pricing/product/%s", productIDs))
}

func (p *PricingAPI) GetGroupPrices(groupID int) ([]byte, error) {
	return p.client.Get(fmt.Sprintf("pricing/group/%d", groupID))
}

func (p *PricingAPI) GetProductConditionPrices(skuIDs string) ([]byte, error) {
	return p.client.Get(fmt.Sprintf("pricing/sku/%s", skuIDs))
}

func (p *PricingAPI) GetMarketPriceByProductConditionID(productConditionID int) ([]byte, error) {
	return p.client.Get(fmt.Sprintf("pricing/marketprices/%d", productConditionID))
}

func (p *PricingAPI) GetProductBuylistPrices(productIDs string) ([]byte, error) {
	return p.client.Get(fmt.Sprintf("pricing/buy/product/%s", productIDs))
}

func (p *PricingAPI) GetProductConditionBuylistPrices(skuIDs string) ([]byte, error) {
	return p.client.Get(fmt.Sprintf("pricing/buy/sku/%s", skuIDs))
}

func (p *PricingAPI) GetGroupBuylistPrices(groupID int) ([]byte, error) {
	return p.client.Get(fmt.Sprintf("pricing/buy/group/%d", groupID))
}
