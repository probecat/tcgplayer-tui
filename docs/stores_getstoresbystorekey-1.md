# Get Store Info

Return general information about the stores specified by the store keys.

This endpoint could be used for a store locator type application.

# OpenAPI definition

```json
{
  "openapi": "3.0.0",
  "info": {
    "version": "v1.39.0",
    "title": "TcgApi"
  },
  "paths": {
    "/stores/{storeKeys}": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "Get Store Info",
        "description": "Return general information about the stores specified by the store keys.",
        "operationId": "Stores_GetStoresByStoreKey",
        "parameters": [
          {
            "name": "storeKeys",
            "in": "path",
            "description": "Required. A list of unique keys used to identify the stores being queried.",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.StoreInfo_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.StoreInfo_"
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
      "TcgApiModel.Store.StoreInfo": {
        "type": "object",
        "properties": {
          "storeKey": {
            "type": "string"
          },
          "name": {
            "type": "string"
          },
          "level": {
            "type": "string"
          },
          "status": {
            "type": "string"
          },
          "isCertifiedHobbyShop": {
            "type": "boolean"
          },
          "isDirect": {
            "type": "boolean"
          },
          "isGoldStar": {
            "type": "boolean"
          },
          "completedSalesRank": {
            "type": "string"
          },
          "emailContact": {
            "type": "string"
          },
          "storefrontUrl": {
            "type": "string"
          },
          "isProStore": {
            "type": "boolean"
          },
          "inventoryValueCurrent": {
            "format": "double",
            "type": "number"
          },
          "inventoryValueLimit": {
            "format": "double",
            "type": "number"
          },
          "productCountCurrent": {
            "format": "int32",
            "type": "integer"
          },
          "productCountLimit": {
            "format": "int32",
            "type": "integer"
          },
          "dailyEntryCountCurrent": {
            "format": "int32",
            "type": "integer"
          },
          "dailyEntryCountLimit": {
            "format": "int32",
            "type": "integer"
          },
          "productPriceMax": {
            "format": "double",
            "type": "number"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Store.StoreInfo_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.StoreInfo"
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