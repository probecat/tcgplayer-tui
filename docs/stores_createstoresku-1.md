# Update SKU inventory

Adds or updates a SKU to the current Store's inventory whose Seller is associated with the user's bearer token making this API call.

[block:code]
{
  "codes": [
    {
      "code": "{\n  \"price\": 0,\n  \"quantity\": 0,\n  \"channelId\": 0\n}",
      "language": "json",
      "name": "Request Example"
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
    "/stores/{storeKey}/inventory/skus/{skuId}": {
      "put": {
        "tags": [
          "Stores"
        ],
        "summary": "Update SKU inventory",
        "description": "Adds or updates a SKU to the current Store's inventory whose Seller is associated with the user's bearer token making this API call.",
        "operationId": "Stores_CreateStoreSku",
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
            "name": "skuId",
            "in": "path",
            "description": "Required. The Id of the SKU to register in inventory.",
            "required": true,
            "schema": {
              "type": "integer",
              "format": "int64"
            }
          }
        ],
        "requestBody": {
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/TcgApiModel.Store.SkuUpdate"
              }
            },
            "text/json": {
              "schema": {
                "$ref": "#/components/schemas/TcgApiModel.Store.SkuUpdate"
              }
            },
            "application/x-www-form-urlencoded": {
              "schema": {
                "$ref": "#/components/schemas/TcgApiModel.Store.SkuUpdate"
              }
            }
          },
          "description": "The SKU to create.",
          "required": true
        },
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.Sku_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.Sku_"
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
      "TcgApiModel.Common.Language": {
        "type": "object",
        "properties": {
          "languageId": {
            "format": "int32",
            "type": "integer"
          },
          "name": {
            "type": "string"
          },
          "abbr": {
            "type": "string"
          }
        }
      },
      "TcgApiModel.Store.Sku": {
        "type": "object",
        "properties": {
          "skuId": {
            "format": "int64",
            "type": "integer"
          },
          "storePriceCustomId": {
            "format": "int64",
            "type": "integer"
          },
          "condition": {
            "$ref": "#/components/schemas/TcgApiModel.Store.Condition"
          },
          "language": {
            "$ref": "#/components/schemas/TcgApiModel.Common.Language"
          },
          "foil": {
            "type": "boolean"
          },
          "price": {
            "format": "double",
            "type": "number"
          },
          "quantity": {
            "format": "int32",
            "type": "integer"
          },
          "isFeatured": {
            "type": "boolean"
          },
          "isCustom": {
            "type": "boolean"
          },
          "title": {
            "type": "string"
          },
          "description": {
            "type": "string"
          },
          "mainImageUrl": {
            "type": "string"
          },
          "additionalImageUrls": {
            "type": "array",
            "items": {
              "type": "string"
            }
          }
        }
      },
      "TcgApiModel.Store.Condition": {
        "type": "object",
        "properties": {
          "conditionId": {
            "format": "int64",
            "type": "integer"
          },
          "name": {
            "type": "string"
          }
        }
      },
      "TcgApiModel.Store.SkuUpdate": {
        "type": "object",
        "properties": {
          "price": {
            "format": "double",
            "type": "number"
          },
          "quantity": {
            "format": "int32",
            "type": "integer"
          },
          "channelId": {
            "format": "int32",
            "type": "integer"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Store.Sku_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.Sku"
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