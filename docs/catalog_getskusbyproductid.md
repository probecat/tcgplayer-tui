# List Product SKUs

This endpoint returns all of the available SKUs for the specified product.

[block:code]
{
  "codes": [
    {
      "code": "{\n    \"success\": true,\n    \"errors\": [\n    string\n    ],\n    \"results\": [\n        {\n            \"skuId\": 0,\n            \"productId\": 0,\n            \"languageId\": 0,\n            \"printingId\": 0,\n            \"conditionId\": 0\n        }\n    ]\n}",
      "language": "text",
      "name": "Response Template"
    },
    {
      "code": "/catalog/products/152944/skus\n\n{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"skuId\": 3546374,\n            \"productId\": 152944,\n            \"languageId\": 1,\n            \"printingId\": 11,\n            \"conditionId\": 1\n        },\n        {\n            \"skuId\": 3546375,\n            \"productId\": 152944,\n            \"languageId\": 1,\n            \"printingId\": 11,\n            \"conditionId\": 2\n        },\n        {\n            \"skuId\": 3546376,\n            \"productId\": 152944,\n            \"languageId\": 1,\n            \"printingId\": 11,\n            \"conditionId\": 3\n        },\n        {\n            \"skuId\": 3546377,\n            \"productId\": 152944,\n            \"languageId\": 1,\n            \"printingId\": 11,\n            \"conditionId\": 4\n        },\n        {\n            \"skuId\": 3546378,\n            \"productId\": 152944,\n            \"languageId\": 1,\n            \"printingId\": 11,\n            \"conditionId\": 5\n        }\n    ]\n}",
      "language": "text",
      "name": "Example Template"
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
    "/catalog/products/{productId}/skus": {
      "get": {
        "tags": [
          "Catalog"
        ],
        "summary": "List Product SKUs",
        "description": "This endpoint returns all of the available SKUs for the specified product.",
        "operationId": "Catalog_GetSkusByProductId",
        "parameters": [
          {
            "name": "productId",
            "in": "path",
            "description": "The Id of the product.",
            "required": true,
            "schema": {
              "type": "integer",
              "format": "int64"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Product found and SKUs returned.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Sku_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Sku_"
                }
              }
            }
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
      "TcgApiModel.Catalog.Sku": {
        "type": "object",
        "properties": {
          "skuId": {
            "format": "int64",
            "type": "integer"
          },
          "productId": {
            "format": "int64",
            "type": "integer"
          },
          "languageId": {
            "format": "int32",
            "type": "integer"
          },
          "printingId": {
            "format": "int32",
            "type": "integer"
          },
          "conditionId": {
            "format": "int32",
            "type": "integer"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Sku_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Catalog.Sku"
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