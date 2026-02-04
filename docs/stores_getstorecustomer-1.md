# Get Customer Summary

Returns the total number of orders and total product dollar amount for all orders a customer has place with the seller.
The token represents the unique seller and customer combination.

The token required for this endpoint can be found by pulling an order or "Search Store Customers".

# OpenAPI definition

```json
{
  "openapi": "3.0.0",
  "info": {
    "version": "v1.39.0",
    "title": "TcgApi"
  },
  "paths": {
    "/stores/{storeKey}/customers/{token}": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "Get Customer Summary",
        "description": "Returns the total number of orders and total product dollar amount for all orders a customer has place with the seller.\r\nThe token represents the unique seller and customer combination.",
        "operationId": "Stores_GetStoreCustomer",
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
            "name": "token",
            "in": "path",
            "description": "Required. Represents the unique seller and customer combination.",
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
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.CustomerOrderSummaryTotal_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.CustomerOrderSummaryTotal_"
                }
              }
            }
          },
          "400": {
            "description": "Bad Request"
          },
          "404": {
            "description": "Not Found"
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
      "TcgApiModel.Store.CustomerOrderSummaryTotal": {
        "type": "object",
        "properties": {
          "totalOrderCount": {
            "format": "int32",
            "type": "integer"
          },
          "totalProductAmount": {
            "format": "double",
            "type": "number"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Store.CustomerOrderSummaryTotal_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.CustomerOrderSummaryTotal"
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