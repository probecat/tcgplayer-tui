# Search Custom Listings.

Retrieves the custom listing by the criteria passed in the querystring.

# OpenAPI definition

```json
{
  "openapi": "3.0.0",
  "info": {
    "version": "v1.39.0",
    "title": "TcgApi"
  },
  "paths": {
    "/stores/{storeKey}/inventory/customListings": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "Search Custom Listings.",
        "description": "Retrieves the custom listing by the criteria passed in the querystring.",
        "operationId": "Stores_GetCustomListing",
        "parameters": [
          {
            "name": "storeKey",
            "in": "path",
            "description": "Required. The unique store key used to identify the caller of the API.",
            "required": true,
            "schema": {
              "type": "string"
            }
          },
          {
            "name": "photoId",
            "in": "query",
            "description": "Required. The unique identifier for any photo associated with the custom listing.",
            "required": true,
            "schema": {
              "type": "string"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "Success, a single CustomListing returned.",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.CustomListing_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.CustomListing_"
                }
              }
            }
          },
          "400": {
            "description": "Bad request, e.g. invalid photoId."
          },
          "404": {
            "description": "Not found, e.g. custom listing not found, custom listing queued for processing, etc."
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
      "TcgApiModel.Store.CustomListing": {
        "type": "object",
        "properties": {
          "customListingId": {
            "type": "string"
          },
          "url": {
            "type": "string"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Store.CustomListing_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.CustomListing"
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