# Event Searching Service API

This README documents the HTTP endpoints that are currently registered in the router and therefore exposed by the running service.

## Base URLs
| Purpose | URL |
| --- | --- |
| API base path | `http://<HTTP_HOST>:<HTTP_PORT>/api/v1` |
| Swagger UI | `http://<HTTP_HOST>:<HTTP_PORT>/swagger/` |
| Swagger JSON | `http://<HTTP_HOST>:<HTTP_PORT>/swagger/doc.json` |

## Endpoint Summary
| Method | Path | Auth | Description | Request format |
| --- | --- | --- | --- | --- |
| GET | `/api/v1/events` | none | List popular events from Redis (falls back to Elasticsearch). | Query params |
| GET | `/api/v1/events/search` | none | Full-text search with filters in Elasticsearch. | Query params |
| GET | `/api/v1/comments/list` | none | List comments for an event. | JSON body (non-standard for GET) |
| GET | `/api/v1/comments/rating` | none | Get aggregated rating for an event. | JSON body (non-standard for GET) |
| POST | `/api/v1/comments` | Bearer JWT | Create a comment for an event. | JSON body |

## Authentication
| Use case | Header |
| --- | --- |
| Create comment | `Authorization: Bearer <JWT>` |

## Endpoints

### GET /api/v1/events
List popular events (hot data) from Redis; falls back to Elasticsearch on cache miss.

**Query parameters**
| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `limit` | int64 | no | Max records to return. |
| `offset` | int64 | no | Number of records to skip. |

**Responses**
| Status | Body |
| --- | --- |
| 200 | `GetEventsResponse` |
| 400 | string (may be empty) |
| 500 | string (may be empty) |

### GET /api/v1/events/search
Full-text search for events in Elasticsearch with optional filters.

**Query parameters**
| Name | Type | Required | Description |
| --- | --- | --- | --- |
| `query` | string | no | Search text (name, description). |
| `performer_id` | int64 | no | Filter by performer ID. |
| `venue_id` | int64 | no | Filter by venue ID. |
| `date_from` | string (RFC3339) | no | Start date (inclusive). |
| `date_to` | string (RFC3339) | no | End date (inclusive). |
| `limit` | int64 | no | Max records to return. |
| `offset` | int64 | no | Number of records to skip. |

**Responses**
| Status | Body |
| --- | --- |
| 200 | `GetEventsFilterResponse` |
| 400 | string (may be empty) |
| 500 | string (may be empty) |

### GET /api/v1/comments/list
List comments for a specific event.

**Important**: This endpoint expects a JSON body even though it is a GET request.

**Request body**
| Field | Type | Required | Constraints | Description |
| --- | --- | --- | --- | --- |
| `event_id` | int64 | yes | min 1 | Event ID. |
| `limit` | int64 | no | 1..100 | Page size. If 0, service uses `COMMENTS_DEFAULT_LIMIT` (default 20). |
| `offset` | int64 | no | 0..1000 | Page offset. |

**Responses**
| Status | Body |
| --- | --- |
| 200 | `GetCommentsResponse` |
| 400 | string (may be empty) |
| 500 | string (may be empty) |

### GET /api/v1/comments/rating
Get aggregated rating for a specific event.

**Important**: This endpoint expects a JSON body even though it is a GET request.

**Request body**
| Field | Type | Required | Constraints | Description |
| --- | --- | --- | --- | --- |
| `event_id` | int64 | yes | min 1 | Event ID. |

**Responses**
| Status | Body |
| --- | --- |
| 200 | `GetRatingResponse` |
| 400 | string (may be empty) |
| 500 | string (may be empty) |

### POST /api/v1/comments
Create a comment for an event.

**Auth**: `Authorization: Bearer <JWT>`

**Request body**
| Field | Type | Required | Constraints | Description |
| --- | --- | --- | --- | --- |
| `event_id` | int64 | yes | min 1 | Event ID. |
| `rating` | int64 | yes | 0..50 | Rating in tenths (e.g., 48 == 4.8). |
| `text` | string | yes | - | Comment text. |
| `nick` | string | yes | - | Display name. |

**Responses**
| Status | Body |
| --- | --- |
| 201 | empty |
| 400 | string (may be empty) |
| 401 | string ("unauthorized") |
| 500 | string (may be empty) |

## Schemas

### EventResponse
| Field | Type | Description |
| --- | --- | --- |
| `id` | int64 | Event ID. |
| `performer_id` | int64 | Performer ID. |
| `venue_id` | int64 | Venue ID. |
| `name` | string | Event name. |
| `date_start` | string (RFC3339) | Event start time. |
| `is_sold_out` | boolean | Sold out flag. |
| `date_sale_start` | string (RFC3339, optional) | Ticket sale start time. |
| `info_header` | string (optional) | Extra info header. |
| `info_body` | string (optional) | Extra info body. |
| `popularity` | int64 | Popularity score. |

### GetEventsResponse
| Field | Type | Description |
| --- | --- | --- |
| `events` | array of `EventResponse` | Event list. |
| `count` | int64 | Total returned count. |

### GetEventsFilterResponse
| Field | Type | Description |
| --- | --- | --- |
| `events` | array of `EventResponse` | Event list. |
| `count` | int64 | Total returned count. |

### SetCommentRequest
| Field | Type | Description |
| --- | --- | --- |
| `event_id` | int64 | Event ID. |
| `rating` | int64 | Rating in tenths (0..50). |
| `text` | string | Comment text. |
| `nick` | string | Display name. |

### GetCommentsRequest
| Field | Type | Description |
| --- | --- | --- |
| `event_id` | int64 | Event ID. |
| `limit` | int64 | Page size. |
| `offset` | int64 | Page offset. |

### Comment
| Field | Type | Description |
| --- | --- | --- |
| `event_id` | int64 | Event ID. |
| `user_id` | int64 | User ID. |
| `nick` | string | Display name. |
| `text` | string | Comment text. |
| `rating` | int64 | Rating in tenths (0..50). |

### GetCommentsResponse
| Field | Type | Description |
| --- | --- | --- |
| `event_id` | int64 | Event ID. |
| `limit` | int64 | Page size. |
| `offset` | int64 | Page offset. |
| `items` | array of `Comment` | Comment list. |

### GetRatingRequest
| Field | Type | Description |
| --- | --- | --- |
| `event_id` | int64 | Event ID. |

### GetRatingResponse
| Field | Type | Description |
| --- | --- | --- |
| `event_id` | int64 | Event ID. |
| `avg` | int64 | Average rating in tenths (0..50). |
| `count` | int64 | Number of ratings. |

## Notes
| Topic | Details |
| --- | --- |
| Rating format | Ratings are stored and returned as integers in tenths (0..50). Clients should divide by 10 to display 0.0..5.0. |
| Non-standard GET bodies | `/comments/list` and `/comments/rating` expect JSON bodies despite being GET requests. |
| Swagger coverage | `docs/swagger.yaml` documents only `/events` and `/events/search`. Comment endpoints are defined in code but not in Swagger. |
| Status code mismatch | `POST /comments` handler returns `201 Created`, while Swagger annotations mention `204`. |
