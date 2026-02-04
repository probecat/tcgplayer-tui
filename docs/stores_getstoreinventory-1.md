# List Product Summary

List Product Summary.

Returns a list of all of the products that are currently for sale in the store.

[block:code]
{
  "codes": [
    {
      "code": "{\n    \"totalItems\": integer,\n    \"success\": boolean,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"productId\": integer,\n            \"name\": string,\n            \"category\": string,\n            \"group\": string,\n            \"rarity\": string,\n            \"number\": boolean,\n            \"skuCount\": integer,\n            \"lowestPrice\": integer,\n            \"skus\": [\n                {\n                    \"skuId\": integer,\n                    \"condition\": {\n                        \"conditionId\": integer, [may return invalid/deprecated conditionIds]\n                        \"name\": \"string\"\n                    },\n                    \"language\": {\n                        \"languageId\": integer,\n                        \"name\": \"string\",\n                        \"abbr\": string\n                    },\n                    \"foil\": boolean,\n                    \"price\": integer,\n                    \"quantity\": integer,\n                    \"isFeatured\": boolean,\n                    \"isCustom\": boolean\n                }\n            ]\n        }\n    ]\n}",
      "language": "json",
      "name": "Response Template"
    },
    {
      "code": "{\n    \"totalItems\": 33220,\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"productId\": 1026,\n            \"name\": \"Ancestral Recall\",\n            \"category\": \"Magic\",\n            \"group\": \"Alpha Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 6499,\n            \"skus\": [\n                {\n                    \"skuId\": 15179,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 6499,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 8938,\n            \"name\": \"Underground Sea\",\n            \"category\": \"Magic\",\n            \"group\": \"Beta Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 5999.95,\n            \"skus\": [\n                {\n                    \"skuId\": 21752,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 5999.95,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 8989,\n            \"name\": \"Black Lotus\",\n            \"category\": \"Magic\",\n            \"group\": \"Unlimited Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 5997.5,\n            \"skus\": [\n                {\n                    \"skuId\": 21803,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 5997.5,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 1283,\n            \"name\": \"Time Vault\",\n            \"category\": \"Magic\",\n            \"group\": \"Alpha Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 5900,\n            \"skus\": [\n                {\n                    \"skuId\": 15425,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 5900,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 8842,\n            \"name\": \"Mox Jet\",\n            \"category\": \"Magic\",\n            \"group\": \"Beta Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 3199.99,\n            \"skus\": [\n                {\n                    \"skuId\": 21660,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 3199.99,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 8946,\n            \"name\": \"Volcanic Island\",\n            \"category\": \"Magic\",\n            \"group\": \"Beta Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 2984,\n            \"skus\": [\n                {\n                    \"skuId\": 21760,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 2984,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 8844,\n            \"name\": \"Mox Ruby\",\n            \"category\": \"Magic\",\n            \"group\": \"Beta Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 2199.99,\n            \"skus\": [\n                {\n                    \"skuId\": 21662,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 2199.99,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 8845,\n            \"name\": \"Mox Sapphire\",\n            \"category\": \"Magic\",\n            \"group\": \"Beta Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 2199.99,\n            \"skus\": [\n                {\n                    \"skuId\": 21663,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 2199.99,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 8932,\n            \"name\": \"Tropical Island\",\n            \"category\": \"Magic\",\n            \"group\": \"Beta Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 1899.99,\n            \"skus\": [\n                {\n                    \"skuId\": 21746,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 1899.99,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        },\n        {\n            \"productId\": 9231,\n            \"name\": \"Time Walk\",\n            \"category\": \"Magic\",\n            \"group\": \"Unlimited Edition\",\n            \"rarity\": \"R\",\n            \"number\": null,\n            \"skuCount\": 1,\n            \"lowestPrice\": 1725,\n            \"skus\": [\n                {\n                    \"skuId\": 22035,\n                    \"condition\": {\n                        \"conditionId\": 1,\n                        \"name\": \"Near Mint\"\n                    },\n                    \"language\": {\n                        \"languageId\": 1,\n                        \"name\": \"English\",\n                        \"abbr\": null\n                    },\n                    \"foil\": false,\n                    \"price\": 1725,\n                    \"quantity\": 2,\n                    \"isFeatured\": null,\n                    \"isCustom\": false\n                }\n            ]\n        }\n    ]\n}",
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
    "/stores/{storeKey}/inventory/products": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "List Product Summary",
        "description": "List Product Summary.",
        "operationId": "Stores_GetStoreInventory",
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
            "name": "categoryId",
            "in": "query",
            "description": "If specified, only return products from this Category.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          },
          {
            "name": "categoryName",
            "in": "query",
            "description": "If specified, only return products from this Category.",
            "required": false,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "groupId",
            "in": "query",
            "description": "If specified, only return products from this Group.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int64"
            }
          },
          {
            "name": "groupName",
            "in": "query",
            "description": "If specified, only return products from this Group.",
            "required": false,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "productName",
            "in": "query",
            "description": "If specified, only return products with names that contain this string.",
            "required": false,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "skuLimit",
            "in": "query",
            "description": "The maximum number of SKUs to use in the inventory summary. Default is 3.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          },
          {
            "name": "sort",
            "in": "query",
            "description": "If specified, sort the results by this value. Default is descending by Price.",
            "required": false,
            "schema": {
              "type": "string"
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
            "description": "Used for paging. The number of StoreProducts to skip. Default is 0.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          },
          {
            "name": "limit",
            "in": "query",
            "description": "Used for paging. The maximum number of StoreProducts to return. Default is 10.",
            "required": false,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.StoreProduct_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.StoreProduct_"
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
      "TcgApiModel.Store.StoreProduct": {
        "type": "object",
        "properties": {
          "productId": {
            "format": "int64",
            "type": "integer"
          },
          "name": {
            "type": "string"
          },
          "category": {
            "type": "string"
          },
          "group": {
            "type": "string"
          },
          "rarity": {
            "type": "string"
          },
          "number": {
            "type": "string"
          },
          "skuCount": {
            "format": "int32",
            "type": "integer"
          },
          "lowestPrice": {
            "format": "double",
            "type": "number"
          },
          "skus": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/TcgApiModel.Store.Sku"
            }
          }
        }
      },
      "TcgApiModel.Common.PagedApiResult_TcgApiModel.Store.StoreProduct_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.StoreProduct"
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