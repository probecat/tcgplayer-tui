# List Related Products

Related Products are other Products that are often purchased along with the specified Product.

Returns a list of products that are frequently purchased with a specific product.

[block:code]
{
  "codes": [
    {
      "code": "{\n    \"totalItems\": integer,\n    \"success\": boolean,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"relatedProductName\": \"string\",\n            \"productId\": integer,\n            \"gameName\": \"string\",\n            \"productName\": \"string\",\n            \"price\": decimal,\n            \"setName\": \"string\"\n        }\n    ]\n}",
      "language": "json",
      "name": "Response Template"
    },
    {
      "code": "{\n    \"totalItems\": 4,\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"relatedProductName\": \"Tropical Island\",\n            \"productId\": 9234,\n            \"gameName\": \"Magic\",\n            \"productName\": \"Ancestral Recall\",\n            \"price\": 397.94,\n            \"setName\": \"Unlimited Edition\"\n        },\n        {\n            \"relatedProductName\": \"Mana Drain\",\n            \"productId\": 3951,\n            \"gameName\": \"Magic\",\n            \"productName\": \"Ancestral Recall\",\n            \"price\": 175.94,\n            \"setName\": \"Legends\"\n        },\n        {\n            \"relatedProductName\": \"Lion's Eye Diamond\",\n            \"productId\": 5129,\n            \"gameName\": \"Magic\",\n            \"productName\": \"Ancestral Recall\",\n            \"price\": 138.55,\n            \"setName\": \"Mirage\"\n        },\n        {\n            \"relatedProductName\": \"Surgical Extraction\",\n            \"productId\": 39452,\n            \"gameName\": \"Magic\",\n            \"productName\": \"Ancestral Recall\",\n            \"price\": 18.98,\n            \"setName\": \"New Phyrexia\"\n        }\n    ]\n}",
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
    "/stores/{storeKey}/inventory/products/{productId}/relatedproducts": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "List Related Products",
        "description": "Related Products are other Products that are often purchased along with the specified Product.",
        "operationId": "Stores_GetRelatedProducts",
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
            "description": "Required. The Id of the Product to get Related Products for.",
            "required": true,
            "schema": {
              "type": "integer",
              "format": "int64"
            }
          },
          {
            "name": "includeGeneric",
            "in": "query",
            "description": "If set to true, generic listings will be returned.  Default is true.",
            "required": false,
            "schema": {
              "type": "boolean"
            }
          },
          {
            "name": "includeCustom",
            "in": "query",
            "description": "If set to true, custom listings will be returned.  Default is true.",
            "required": false,
            "schema": {
              "type": "boolean"
            }
          },
          {
            "name": "channelId",
            "in": "query",
            "description": "The channel to search for results.  Defaults to 0, the TCG Marketplace.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          },
          {
            "name": "includeExcludedCategories",
            "in": "query",
            "description": "If true, will return results for excluded categories.  Default is false.",
            "required": false,
            "schema": {
              "type": "boolean"
            }
          },
          {
            "name": "offset",
            "in": "query",
            "description": "Used for paging. The number of Related Products to skip. Default is 0.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          },
          {
            "name": "limit",
            "in": "query",
            "description": "Used for paging. The maximum number of Related Products to return. Default is 10.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          },
          {
            "name": "myInventoryOnly",
            "in": "query",
            "description": "If true, only return Related Products the seller has in stock.\r\nOtherwise, return all Related Products.  Default is false.",
            "required": false,
            "schema": {
              "type": "boolean"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK, valid request made.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.RelatedProduct_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.RelatedProduct_"
                }
              }
            }
          },
          "400": {
            "description": "Bad Request, e.g. invalid limit, offset, channelId, etc."
          },
          "404": {
            "description": "The productId specified was not found."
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
      "TcgApiModel.Store.RelatedProduct": {
        "type": "object",
        "properties": {
          "relatedProductName": {
            "type": "string"
          },
          "productId": {
            "format": "int64",
            "type": "integer"
          },
          "gameName": {
            "type": "string"
          },
          "productName": {
            "type": "string"
          },
          "price": {
            "format": "double",
            "type": "number"
          },
          "setName": {
            "type": "string"
          }
        }
      },
      "TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.RelatedProduct_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.RelatedProduct"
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