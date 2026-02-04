# Get Order Manifest

Get Order Manifest.

[block:code]
{
  "codes": [
    {
      "code": "{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"orderTypes\": [\n                {\n                    \"id\": 0,\n                    \"name\": \"Unknown\"\n                },\n                {\n                    \"id\": 1,\n                    \"name\": \"Normal\"\n                },\n                {\n                    \"id\": 2,\n                    \"name\": \"Direct\"\n                }\n            ],\n            \"orderChannelTypes\": [\n                {\n                    \"id\": 0,\n                    \"name\": \"Marketplace\"\n                },\n                {\n                    \"id\": 1,\n                    \"name\": \"Website\"\n                },\n                {\n                    \"id\": 1000,\n                    \"name\": \"Unknown\"\n                }\n            ],\n            \"orderStatusTypes\": [\n                {\n                    \"id\": 0,\n                    \"name\": \"Unknown\"\n                },\n                {\n                    \"id\": 1,\n                    \"name\": \"Processing\"\n                },\n                {\n                    \"id\": 2,\n                    \"name\": \"Ready To Ship\"\n                },\n                {\n                    \"id\": 3,\n                    \"name\": \"Shipped\"\n                },\n                {\n                    \"id\": 4,\n                    \"name\": \"Delivered\"\n                },\n                {\n                    \"id\": 5,\n                    \"name\": \"Cancelled\"\n                }\n            ],\n            \"orderPickupStatusTypes\": [\n                {\n                    \"id\": 0,\n                    \"name\": \"Unknown\"\n                },\n                {\n                    \"id\": 1,\n                    \"name\": \"Received\"\n                },\n                {\n                    \"id\": 2,\n                    \"name\": \"Pulling\"\n                },\n                {\n                    \"id\": 3,\n                    \"name\": \"Ready for Pickup\"\n                },\n                {\n                    \"id\": 4,\n                    \"name\": \"Picked Up\"\n                },\n                {\n                    \"id\": 5,\n                    \"name\": \"Cancelled\"\n                }\n            ],\n            \"orderDeliveryTypes\": [\n                {\n                    \"id\": 0,\n                    \"name\": \"Unknown\"\n                },\n                {\n                    \"id\": 1,\n                    \"name\": \"Standard\"\n                },\n                {\n                    \"id\": 2,\n                    \"name\": \"Expedited\"\n                },\n                {\n                    \"id\": 3,\n                    \"name\": \"International\"\n                },\n                {\n                    \"id\": 4,\n                    \"name\": \"InStorePickup\"\n                }\n            ],\n            \"orderPresaleStatusTypes\": [\n                {\n                    \"id\": 0,\n                    \"name\": \"Unknown\"\n                },\n                {\n                    \"id\": 1,\n                    \"name\": \"Non-Presale\"\n                },\n                {\n                    \"id\": 2,\n                    \"name\": \"Presale\"\n                }\n            ],\n            \"orderRefundTypes\": [\n                {\n                    \"id\": 0,\n                    \"name\": \"Unknown\"\n                },\n                {\n                    \"id\": 1,\n                    \"name\": \"Full\"\n                },\n                {\n                    \"id\": 2,\n                    \"name\": \"Partial\"\n                }\n            ]\n        }\n    ]\n}",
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
    "/stores/{storeKey}/orders/manifest": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "Get Order Manifest",
        "description": "Get Order Manifest.",
        "operationId": "Stores_GetStoreOrderManifest",
        "parameters": [
          {
            "name": "storeKey",
            "in": "path",
            "description": "Required. A unique key used to identify the caller of the API.",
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
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.OrderManifest_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.OrderManifest_"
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
      "TcgApiModel.Store.OrderManifest": {
        "type": "object",
        "properties": {
          "orderTypes": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.GenericType"
            }
          },
          "orderChannelTypes": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.GenericType"
            }
          },
          "orderStatusTypes": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.GenericType"
            }
          },
          "orderPickupStatusTypes": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.GenericType"
            }
          },
          "orderDeliveryTypes": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.GenericType"
            }
          },
          "orderPresaleStatusTypes": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.GenericType"
            }
          },
          "orderRefundTypes": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.GenericType"
            }
          }
        }
      },
      "TcgApiModel.Store.GenericType": {
        "type": "object",
        "properties": {
          "id": {
            "format": "int32",
            "type": "integer"
          },
          "name": {
            "type": "string"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Store.OrderManifest_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.OrderManifest"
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