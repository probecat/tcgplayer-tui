# List All Category Printings

This endpoint returns all available printings associated with the specified category.

Returns all of the different printing options for a specific product line. For some products that means Foil and Normal, but other products can have more or fewer options.

[block:code]
{
  "codes": [
    {
      "code": "{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"printingId\": integer,\n            \"name\": \"string\",\n            \"displayOrder\": integer,\n            \"modifiedOn\": \"datetime\"\n        },\n        {\n            \"printingId\": integer,\n            \"name\": \"string\",\n            \"displayOrder\": integer,\n            \"modifiedOn\": \"datetime\"\n        }\n    ]\n}",
      "language": "json",
      "name": "Response Template"
    },
    {
      "code": "/catalog/categories/1/printings\n\n{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"printingId\": 1,\n            \"name\": \"Normal\",\n            \"displayOrder\": 1,\n            \"modifiedOn\": \"2013-04-03T11:43:38.8\"\n        },\n        {\n            \"printingId\": 2,\n            \"name\": \"Foil\",\n            \"displayOrder\": 2,\n            \"modifiedOn\": \"2013-04-03T11:43:38.8\"\n        }\n    ]\n}",
      "language": "json",
      "name": "Example Response #1"
    },
    {
      "code": "/catalog/categories/5/printings\n\n{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"printingId\": 13,\n            \"name\": \"Normal\",\n            \"displayOrder\": 1,\n            \"modifiedOn\": \"2013-04-03T11:43:38.8\"\n        }\n    ]\n}",
      "language": "json",
      "name": "Example Response #2"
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
    "/catalog/categories/{categoryId}/printings": {
      "get": {
        "tags": [
          "Catalog"
        ],
        "summary": "List All Category Printings",
        "description": "This endpoint returns all available printings associated with the specified category.",
        "operationId": "Catalog_GetCategoryPrintings",
        "parameters": [
          {
            "name": "categoryId",
            "in": "path",
            "description": "The Id of the category whose printings should be returned.",
            "required": true,
            "schema": {
              "type": "integer",
              "format": "int32"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Category found and printings returned.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Printing_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Printing_"
                }
              }
            }
          },
          "400": {
            "description": "CategoryId is less than or equal to 0."
          },
          "404": {
            "description": "Category could not be found or no printings found."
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
      "TcgApiModel.Catalog.Printing": {
        "type": "object",
        "properties": {
          "printingId": {
            "format": "int32",
            "type": "integer"
          },
          "name": {
            "type": "string"
          },
          "displayOrder": {
            "format": "int32",
            "type": "integer"
          },
          "modifiedOn": {
            "format": "date-time",
            "type": "string"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Catalog.Printing_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Catalog.Printing"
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