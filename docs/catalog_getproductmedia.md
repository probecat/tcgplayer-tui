# List All Product Media Types

Returns all available media (e.g. images) associated with the specified product.

This endpoint can be used to return the URL of a product picture. It makes it so you can display that shiny Charizard on your page more easily. The product details page will also return an image URL so this endpoint doesn't need to be called if an application is already calling the Get Product Details endpoint.

[block:code]
{
  "codes": [
    {
      "code": "{\n  \"success\": true,\n  \"errors\": [\n    \"string\"\n  ],\n  \"results\": [\n    {\n      \"mediaType\": \"string\",\n      \"contentList\": [\n        {\n          \"url\": \"string\",\n          \"displayOrder\": 0\n        }\n      ]\n    }\n  ]\n}",
      "language": "json",
      "name": "Response Template"
    },
    {
      "code": "/catalog/products/126022/media\n\n{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"mediaType\": \"images\",\n            \"contentList\": [\n                {\n                    \"url\": \"https://6d4be195623157e28848-7697ece4918e0a73861de0eb37d08968.ssl.cf1.rackcdn.com/126022_200w.jpg\",\n                    \"displayOrder\": 1\n                }\n            ]\n        }\n    ]\n}",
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
    "/catalog/products/{productId}/media": {
      "get": {
        "tags": [
          "Catalog"
        ],
        "summary": "List All Product Media Types",
        "description": "Returns all available media (e.g. images) associated with the specified product.",
        "operationId": "Catalog_GetProductMedia",
        "parameters": [
          {
            "name": "productId",
            "in": "path",
            "description": "The Id of the product whose media should be returned.",
            "required": true,
            "schema": {
              "type": "integer",
              "format": "int64"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Product found and media returned.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Media_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Media_"
                }
              }
            }
          },
          "400": {
            "description": "ProductId is less than or equal to 0."
          },
          "404": {
            "description": "Product not found or media not found."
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
      "TcgApiModel.Catalog.Media": {
        "type": "object",
        "properties": {
          "mediaType": {
            "type": "string"
          },
          "contentList": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Catalog.Content"
            }
          }
        }
      },
      "TcgApiModel.Catalog.Content": {
        "type": "object",
        "properties": {
          "url": {
            "type": "string"
          },
          "displayOrder": {
            "format": "int32",
            "type": "integer"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Media_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Catalog.Media"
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