# API Documentation

## Auth

### Register
- Endpoint: `POST /api/auth/register`
- Body:
  - `email` (string)
  - `password` (string)
- Response: `201 Created`

### Login
- Endpoint: `POST /api/auth/login`
- Body:
  - `email` (string)
  - `password` (string)
- Response: `200 OK`
  - `token`

## URL Management

### Shorten URL
- Endpoint: `POST /api/url/shorten`
- Authorization: Bearer token
- Body:
  - `original_url` (string)
  - `custom_alias` (string, optional)
  - `expires_at` (RFC3339 timestamp, optional)

### List URLs
- Endpoint: `GET /api/url/all`
- Authorization: Bearer token
- Response: List of user-specific shortened URLs

### Delete URL
- Endpoint: `DELETE /api/url/:id`
- Authorization: Bearer token

## Redirect

- Endpoint: `GET /:shortCode`
- Response: `302 Found` redirect to original URL

## Analytics

- Endpoint: `GET /api/analytics/:shortCode`
- Authorization: Bearer token
- Response: list of analytic events for the short code

## Health

- Endpoint: `GET /health`
- Response: status and timestamp
