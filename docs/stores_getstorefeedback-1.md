# Get Store Feedback

Return feedback information about the Store specified by the storeKey.

All feedback data is included for different feedback categories. Only works on the currently authenticated store.

[block:code]
{
  "codes": [
    {
      "code": "{\n    \"success\": boolean,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"positive30DayCount\": integer,\n            \"neutral30DayCount\": integer,\n            \"negative30DayCount\": integer,\n            \"positive90DayCount\": integer,\n            \"neutral90DayCount\": integer,\n            \"negative90DayCount\": integer,\n            \"positive365DayCount\": integer,\n            \"neutral365DayCount\": integer,\n            \"negative365DayCount\": integer,\n            \"positiveLifetimeCount\": integer,\n            \"neutralLifetimeCount\": integer,\n            \"negativeLifetimeCount\": integer\n        }\n    ]\n}",
      "language": "json",
      "name": "Response Template"
    },
    {
      "code": "{\n    \"success\": true,\n    \"errors\": [],\n    \"results\": [\n        {\n            \"positive30DayCount\": 0,\n            \"neutral30DayCount\": 0,\n            \"negative30DayCount\": 0,\n            \"positive90DayCount\": 1,\n            \"neutral90DayCount\": 0,\n            \"negative90DayCount\": 0,\n            \"positive365DayCount\": 1,\n            \"neutral365DayCount\": 0,\n            \"negative365DayCount\": 0,\n            \"positiveLifetimeCount\": 286,\n            \"neutralLifetimeCount\": 0,\n            \"negativeLifetimeCount\": 0\n        }\n    ]\n}",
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
    "/stores/{storeKey}/feedback": {
      "get": {
        "tags": [
          "Stores"
        ],
        "summary": "Get Store Feedback",
        "description": "Return feedback information about the Store specified by the storeKey.",
        "operationId": "Stores_GetStoreFeedback",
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
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.FeedbackRating_"
                }
              },
              "text/json": {
                "schema": {
                  "$ref": "#/components/schemas/TcgApiModel.Common.ApiResult_TcgApiModel.Store.FeedbackRating_"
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
      "TcgApiModel.Store.FeedbackRating": {
        "type": "object",
        "properties": {
          "positive30DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "neutral30DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "negative30DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "positive90DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "neutral90DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "negative90DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "positive365DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "neutral365DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "negative365DayCount": {
            "format": "int32",
            "type": "integer"
          },
          "positiveLifetimeCount": {
            "format": "int32",
            "type": "integer"
          },
          "neutralLifetimeCount": {
            "format": "int32",
            "type": "integer"
          },
          "negativeLifetimeCount": {
            "format": "int32",
            "type": "integer"
          }
        }
      },
      "TcgApiModel.Common.ApiResult_TcgApiModel.Store.FeedbackRating_": {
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
              "$ref": "#/components/schemas/TcgApiModel.Store.FeedbackRating"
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