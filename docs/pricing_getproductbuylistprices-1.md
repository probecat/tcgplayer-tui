# List Product Buylist Prices

Returns all product buylist prices for the Ids specified.  Buylist prices that could
be found are returned in the results array in the response.  Buylist prices that
could not be found are indicated in the errors array.

This endpoint breaks down pricing data by SKU, which means it returns pricing for different conditions of a specific product.

[block:code]
{
  "codes": [
    {
      "code": "{\n  \"success\": true,\n  \"errors\": [\n    \"string\"\n  ],\n  \"results\": [\n    {\n      \"productId\": 0,\n      \"prices\": {},\n      \"skus\": [\n        {\n          \"skuId\": 0,\n          \"prices\": {}\n        }\n      ]\n    }\n  ]\n}",
      "language": "json",
      "name": "Response Template"
    },
    {
      "code": "/pricing/buy/product/83143,6775,15024,7121,38058,96171,3784,11888\n\n{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"productId\": 3784,\n            \"prices\": {\n                \"high\": 31.76,\n                \"market\": 47.15\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 17737,\n                    \"prices\": {\n                        \"high\": 31.76,\n                        \"market\": 47.15\n                    }\n                },\n                {\n                    \"skuId\": 335167,\n                    \"prices\": {\n                        \"high\": 26.57,\n                        \"market\": 28.36\n                    }\n                },\n                {\n                    \"skuId\": 366683,\n                    \"prices\": {\n                        \"high\": 28.88,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 839511,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 799589,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                }\n            ]\n        },\n        {\n            \"productId\": 6775,\n            \"prices\": {\n                \"high\": null,\n                \"market\": null\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 44060,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 369537,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 20256,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 338021,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 849101,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 809179,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                }\n            ]\n        },\n        {\n            \"productId\": 7121,\n            \"prices\": {\n                \"high\": 0.01,\n                \"market\": 0.01\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 20587,\n                    \"prices\": {\n                        \"high\": 0.01,\n                        \"market\": 0.01\n                    }\n                },\n                {\n                    \"skuId\": 44391,\n                    \"prices\": {\n                        \"high\": 9.88,\n                        \"market\": 6.92\n                    }\n                },\n                {\n                    \"skuId\": 842397,\n                    \"prices\": {\n                        \"high\": 9.5,\n                        \"market\": 7.77\n                    }\n                },\n                {\n                    \"skuId\": 802475,\n                    \"prices\": {\n                        \"high\": 10.78,\n                        \"market\": 2.95\n                    }\n                },\n                {\n                    \"skuId\": 338352,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 369868,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                }\n            ]\n        },\n        {\n            \"productId\": 11888,\n            \"prices\": {\n                \"high\": 1.5,\n                \"market\": 1.16\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 23961,\n                    \"prices\": {\n                        \"high\": 1.5,\n                        \"market\": 1.16\n                    }\n                },\n                {\n                    \"skuId\": 47765,\n                    \"prices\": {\n                        \"high\": 3.11,\n                        \"market\": 3.82\n                    }\n                },\n                {\n                    \"skuId\": 342012,\n                    \"prices\": {\n                        \"high\": 0.78,\n                        \"market\": 0.62\n                    }\n                },\n                {\n                    \"skuId\": 373528,\n                    \"prices\": {\n                        \"high\": 1,\n                        \"market\": 0.87\n                    }\n                },\n                {\n                    \"skuId\": 796738,\n                    \"prices\": {\n                        \"high\": 2.96,\n                        \"market\": 1.42\n                    }\n                },\n                {\n                    \"skuId\": 836660,\n                    \"prices\": {\n                        \"high\": 2.57,\n                        \"market\": null\n                    }\n                }\n            ]\n        },\n        {\n            \"productId\": 15024,\n            \"prices\": {\n                \"high\": 0.02,\n                \"market\": null\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 4529,\n                    \"prices\": {\n                        \"high\": 0.91,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 830250,\n                    \"prices\": {\n                        \"high\": 0.58,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 790328,\n                    \"prices\": {\n                        \"high\": 0.09,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 4527,\n                    \"prices\": {\n                        \"high\": 0.02,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 376072,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 344556,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 360314,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 810289,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                }\n            ]\n        },\n        {\n            \"productId\": 38058,\n            \"prices\": {\n                \"high\": null,\n                \"market\": null\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 407656,\n                    \"prices\": {\n                        \"high\": 2.55,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 837145,\n                    \"prices\": {\n                        \"high\": 3.78,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 797223,\n                    \"prices\": {\n                        \"high\": 1.61,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 409882,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 408908,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                }\n            ]\n        },\n        {\n            \"productId\": 83143,\n            \"prices\": {\n                \"high\": null,\n                \"market\": null\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 1187189,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 1187190,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 1187191,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 1187194,\n                    \"prices\": {\n                        \"high\": 0.21,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 1187195,\n                    \"prices\": {\n                        \"high\": 0.01,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 1187196,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                }\n            ]\n        },\n        {\n            \"productId\": 96171,\n            \"prices\": {\n                \"high\": null,\n                \"market\": null\n            },\n            \"skus\": [\n                {\n                    \"skuId\": 2733203,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 2733202,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                },\n                {\n                    \"skuId\": 2733201,\n                    \"prices\": {\n                        \"high\": null,\n                        \"market\": null\n                    }\n                }\n            ]\n        }\n    ]\n}",
      "language": "json",
      "name": "Example Response #1"
    }
  ]
}
[/block]

# OpenAPI definition

```json
{
  "openapi": "3.0.0",
  "info": {
    "version": "v1.39.0",
    "title": "TcgApi"
  },
  "paths": {
    "/pricing/buy/product/{productIds}": {
      "get": {
        "tags": [
          "Pricing"
        ],
        "summary": "List Product Buylist Prices",
        "description": "Returns all product buylist prices for the Ids specified.  Buylist prices that could\r\nbe found are returned in the results array in the response.  Buylist prices that\r\ncould not be found are indicated in the errors array.",
        "operationId": "Pricing_GetProductBuylistPrices",
        "parameters": [
          {
            "name": "productIds",
            "in": "path",
            "description": "A comma delimited list of Ids for the Products being queried.",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Product buylist prices were found for all of the specified product Ids.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Pricing.ProductBuylistPrice_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Pricing.ProductBuylistPrice_"
                }
              }
            }
          },
          "207": {
            "description": "Some product buylist prices found.  Those that were found are returned.  Those that\r\nwere not are indicated by an error message.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Pricing.ProductBuylistPrice_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Pricing.ProductBuylistPrice_"
                }
              }
            }
          },
          "400": {
            "description": "No Ids were specified."
          },
          "404": {
            "description": "No product buylist prices were found associated with the specified Ids or all Ids\r\nwere invalid."
          }
        }
      }
    }
  },
  "servers": [
    {
      "url": "https://api.tcgplayer.com"
    }
  ],
  "components": {
    "schemas": {
      "TcgApiModel.Pricing.ProductBuylistPrice": {
        "type": "object",
        "properties": {
          "productId": {
            "format": "int64",
            "type": "integer"
          },
          "prices": {
            "type": "object",
            "additionalProperties": {
              "format": "double",
              "type": "number"
            }
          },
          "skus": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Pricing.ProductConditionBuylistPrice"
            }
          }
        }
      },
      "TcgApiModel.Pricing.ProductConditionBuylistPrice": {
        "type": "object",
        "properties": {
          "skuId": {
            "format": "int64",
            "type": "integer"
          },
          "prices": {
            "type": "object",
            "additionalProperties": {
              "format": "double",
              "type": "number"
            }
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Pricing.ProductBuylistPrice_": {
        "type": "object",
        "properties": {
          "success": {
            "type": "boolean"
          },
          "errors": {
            "type": "array",
            "items": {
              "type": "string"
            }
          },
          "results": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Pricing.ProductBuylistPrice"
            }
          }
        }
      }
    }
  },
  "x-readme": {
    "explorer-enabled": true,
    "proxy-enabled": true
  },
  "_id": "5ed998564e76c80011699dc0"
}
```