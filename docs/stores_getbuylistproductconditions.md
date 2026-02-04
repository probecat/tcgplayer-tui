# Get the Product Conditions for a Product on a Store's Buylist.

# OpenAPI definition

```json
{
  "openapi": "3.0.0",
  "info": {
    "version": "v1.39.0",
    "title": "TcgApi"
  },
  "paths": {
    "/stores/{storeKey}/buylist/{productId}": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "Get the Product Conditions for a Product on a Store's Buylist.",
        "operationId": "Stores_GetBuylistProductConditions",
        "parameters": [
          {
            "name": "storeKey",
            "in": "path",
            "description": "Required. A unique key used to identify the caller of the API.",
            "required": true,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "productId",
            "in": "path",
            "description": "Required. The ProductId to get Product Conditions for.",
            "required": true,
            "schema": {
              "type": "integer",
              "format": "int64"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.BuylistProductConditions_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.BuylistProductConditions_"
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
      "TcgApiModel.Store.BuylistProductConditions": {
        "type": "object",
        "properties": {
          "productConditions": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.BuylistProductCondition"
            }
          },
          "productId": {
            "format": "int64",
            "type": "integer"
          },
          "productImageUrl": {
            "type": "string"
          },
          "productName": {
            "type": "string"
          },
          "setName": {
            "type": "string"
          }
        }
      },
      "TcgApiModel.Store.BuylistProductCondition": {
        "type": "object",
        "properties": {
          "conditionName": {
            "type": "string"
          },
          "isFoil": {
            "type": "boolean"
          },
          "price": {
            "format": "double",
            "type": "number"
          },
          "productConditionId": {
            "format": "int64",
            "type": "integer"
          },
          "quantity": {
            "format": "int32",
            "type": "integer"
          }
        }
      },
      "TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.BuylistProductConditions_": {
        "type": "object",
        "properties": {
          "totalItems": {
            "format": "int32",
            "type": "integer"
          },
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
              "$ref": "#/components/schemas/TcgApiModel.Store.BuylistProductConditions"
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