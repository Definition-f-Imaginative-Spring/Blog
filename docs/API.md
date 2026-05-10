# Spring-Blog API Documentation

## Base URL

```
http://localhost:8090/api/v1
```

## Authentication

Most endpoints require JWT authentication via the `Authorization` header:

```
Authorization: Bearer <token>
```

## Common Response Format

### Success Response

```json
{
  "code": 200,
  "message": "success",
  "data": { ... }
}
```

### Error Response

```json
{
  "code": 400,
  "message": "error message",
  "data": null
}
```

### Pagination Response

```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [...],
    "total": 100,
    "page": 1,
    "page_size": 10
  }
}
```

---

## Endpoints

---

### 1. Health Check

#### GET /health

Check if the API is running.

**Response:**
```json
{
  "status": "ok",
  "message": "Blog API is running"
}
```

---

### 2. Authentication APIs

#### POST /auth/register

Register a new user account.

**Request Body:**
```json
{
  "username": "string (3-50 characters)",
  "password": "string (6-300 characters)",
  "confirm_password": "string",
  "email": "string (valid email)",
  "captcha": "string (6-digit email code)"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 1,
    "username": "user123",
    "email": "user@example.com",
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

---

#### POST /auth/login

User login.

**Request Body:**
```json
{
  "username": "string",
  "password": "string",
  "captcha_id": "string",
  "captcha": "string (4-character code)"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "user_id": 1,
    "username": "user123",
    "email": "user@example.com",
    "avatar": "/uploads/avatars/xxx.png",
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### POST /auth/email/code

Send email verification code.

**Request Body:**
```json
{
  "email": "string (valid email)"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### POST /auth/password/reset

Reset password using email verification code.

**Request Body:**
```json
{
  "email": "string (valid email)",
  "captcha": "string (6-digit code)",
  "password": "string (6-50 characters)",
  "confirm_password": "string"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### POST /auth/refresh

Refresh JWT token.

**Headers:**
```
Authorization: Bearer <expired_token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-02T00:00:00Z"
  }
}
```

---

#### GET /auth/captcha

Get graphic captcha.

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "captcha_id": "uuid-string",
    "image": "data:image/png;base64,..."
  }
}
```

---

#### POST /auth/logout

User logout (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 3. User APIs

#### GET /user/profile

Get current user profile (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "username": "user123",
    "email": "user@example.com",
    "avatar": "/uploads/avatars/xxx.png",
    "status": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "roles": ["admin", "user"]
  }
}
```

---

#### PUT /user/password

Change password (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "old_password": "string",
  "new_password": "string (6-18 characters)",
  "confirm_password": "string"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### PUT /user/email

Update email (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "password": "string",
  "email": "string (valid email)"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### PUT /user/username

Update username (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "username": "string (3-50 characters)"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### POST /user/avatar

Upload avatar (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

**Form Data:**
```
avatar: file (image)
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "avatar": "/uploads/avatars/xxx.png"
  }
}
```

---

#### GET /user/menu-permission

Get user menu and permissions (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "menus": [
      {
        "id": 1,
        "title": "Dashboard",
        "icon": "dashboard",
        "uri": "/dashboard",
        "type": "menu"
      }
    ],
    "permissions": [
      "article:create",
      "article:update",
      "user:manage"
    ]
  }
}
```

---

### 4. Admin User APIs (Requires Permission)

#### POST /user/admin/users

Create a new user (requires admin permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "username": "string (3-50 characters)",
  "password": "string (6-50 characters)",
  "confirm_password": "string",
  "email": "string (valid email)",
  "status": 0,
  "roles": ["admin", "user"]
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### GET /user/admin/users

List users with pagination (requires admin permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number (default: 1) |
| page_size | int | Page size (default: 10) |
| username | string | Filter by username |
| email | string | Filter by email |
| status | string | Filter by status (0: disabled, 1: active) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "username": "user123",
        "email": "user@example.com",
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### PUT /user/admin/users/:id

Update user (requires admin permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "username": "string",
  "email": "string",
  "status": 0,
  "password": "string",
  "confirm_password": "string",
  "roles": ["admin", "user"]
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /user/admin/users/:id

Delete user (requires admin permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 5. Article APIs

#### GET /article

List articles with pagination (public).

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number (default: 1) |
| page_size | int | Page size (default: 10) |
| title | string | Filter by title |
| category_id | int | Filter by category ID |
| tag_id | int | Filter by tag ID |
| status | int | Filter by status (0: draft, 1: published, 2: archived) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "title": "Article Title",
        "summary": "Article summary...",
        "cover": "/uploads/articles/xxx.png",
        "category": {
          "id": 1,
          "name": "Technology"
        },
        "tags": [
          {"id": 1, "name": "Go"},
          {"id": 2, "name": "API"}
        ],
        "author": {
          "id": 1,
          "username": "author",
          "avatar": "/uploads/avatars/xxx.png"
        },
        "view_count": 100,
        "like_count": 10,
        "comment_count": 5,
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z",
        "updated_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 100,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /article/stats

Get article statistics (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_articles": 50,
    "published_articles": 40,
    "draft_articles": 5,
    "archived_articles": 5,
    "total_views": 10000,
    "total_likes": 500,
    "total_comments": 200
  }
}
```

---

#### GET /article/:id

Get article detail (public).

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "title": "Article Title",
    "content": "Article content...",
    "summary": "Article summary...",
    "cover": "/uploads/articles/xxx.png",
    "category": {
      "id": 1,
      "name": "Technology"
    },
    "tags": [
      {"id": 1, "name": "Go"},
      {"id": 2, "name": "API"}
    ],
    "author": {
      "id": 1,
      "username": "author",
      "avatar": "/uploads/avatars/xxx.png"
    },
    "view_count": 100,
    "like_count": 10,
    "comment_count": 5,
    "is_liked": false,
    "status": 1,
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### POST /article

Create article (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "title": "string (1-255 characters)",
  "content": "string",
  "status": 0,
  "category_id": 1,
  "cover": "string (URL)",
  "summary": "string (max 500)",
  "tag_ids": [1, 2, 3]
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### POST /article/upload/image

Upload article image (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
Content-Type: multipart/form-data
```

**Form Data:**
```
image: file (image)
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "url": "/uploads/articles/20240101/xxx.png"
  }
}
```

---

#### PUT /article/:id

Update article (requires authentication and article ownership/permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "title": "string",
  "content": "string",
  "status": 1,
  "category_id": 1,
  "cover": "string",
  "summary": "string",
  "tag_ids": [1, 2]
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /article/:id

Delete article (requires authentication and article ownership/permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 6. Comment APIs

#### GET /comment

List comments by article (public).

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| article_id | int | Article ID (required) |
| status | int | Filter by status (0: pending, 1: approved, 2: rejected) |
| page | int | Page number |
| page_size | int | Page size |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "content": "Great article!",
        "author": {
          "id": 1,
          "username": "commenter",
          "avatar": "/uploads/avatars/xxx.png"
        },
        "parent_id": 0,
        "sort": 0,
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 50,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /comment/count

Get comment count by article (public).

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| article_id | int | Article ID (required) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "count": 10
  }
}
```

---

#### GET /comment/:id

Get comment detail (public).

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "content": "Great article!",
    "article_id": 1,
    "author": {
      "id": 1,
      "username": "commenter",
      "avatar": "/uploads/avatars/xxx.png"
    },
    "parent_id": 0,
    "sort": 0,
    "status": 1,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### POST /comment

Create comment (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "article_id": 1,
  "content": "string (required)",
  "parent_id": 0,
  "sort": 0
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### PUT /comment/:id

Update comment (requires authentication and comment ownership/permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "content": "string",
  "sort": 0
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /comment/:id

Delete comment (requires authentication and comment ownership/permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 7. Like APIs

#### GET /like/count/:article_id

Get like count for an article (public).

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "article_id": 1,
    "count": 100
  }
}
```

---

#### POST /like/toggle

Toggle like status (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "article_id": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "liked": true,
    "count": 101
  }
}
```

---

#### GET /like/status/:article_id

Check if user liked an article (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "article_id": 1,
    "liked": true
  }
}
```

---

#### POST /like/batch/count

Batch get like counts (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "article_ids": [1, 2, 3, 4, 5]
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "counts": {
      "1": 100,
      "2": 50,
      "3": 30,
      "4": 20,
      "5": 10
    }
  }
}
```

---

#### POST /like/batch/status

Batch check like status (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "article_ids": [1, 2, 3]
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "status": {
      "1": true,
      "2": false,
      "3": true
    }
  }
}
```

---

### 8. Tag APIs

#### GET /tag

List tags with pagination (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| page_size | int | Page size |
| name | string | Filter by name |
| status | int | Filter by status (0: disabled, 1: active) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "Go",
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 20,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /tag/all

Get all tags (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {"id": 1, "name": "Go"},
    {"id": 2, "name": "Python"}
  ]
}
```

---

#### GET /tag/:id

Get tag by ID (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "Go",
    "status": 1,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### POST /tag

Create tag (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string (1-64 characters)",
  "status": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### PUT /tag/:id

Update tag (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string",
  "status": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /tag/:id

Delete tag (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 9. Category APIs

#### GET /category

List categories with pagination (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| page_size | int | Page size |
| name | string | Filter by name |
| status | int | Filter by status (0: disabled, 1: active) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "Technology",
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /category/all

Get all categories (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {"id": 1, "name": "Technology"},
    {"id": 2, "name": "Life"}
  ]
}
```

---

#### GET /category/:id

Get category by ID (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "Technology",
    "status": 1,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### POST /category

Create category (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string (1-64 characters)",
  "status": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### PUT /category/:id

Update category (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string",
  "status": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /category/:id

Delete category (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 10. Menu APIs (Requires Permission)

#### GET /menu

List menus with pagination (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| page_size | int | Page size |
| title | string | Filter by title |
| status | int | Filter by status (0: disabled, 1: active) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "parent_id": 0,
        "title": "Dashboard",
        "type": "menu",
        "icon": "dashboard",
        "uri": "/dashboard",
        "sort": 1,
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 20,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /menu/:id

Get menu by ID (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "parent_id": 0,
    "title": "Dashboard",
    "type": "menu",
    "icon": "dashboard",
    "uri": "/dashboard",
    "sort": 1,
    "status": 1,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### POST /menu

Create menu (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "parent_id": 0,
  "title": "string (1-50 characters)",
  "type": "catalogue|menu",
  "status": 1,
  "icon": "string",
  "uri": "string (1-50 characters)",
  "sort": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### PUT /menu

Update menu (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "id": 1,
  "title": "string",
  "type": "catalogue|menu",
  "status": 1,
  "icon": "string",
  "uri": "string",
  "sort": 1,
  "parent_id": 0
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /menu/:id

Delete menu (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 11. Role APIs (Requires Permission)

#### GET /role/all

Get all roles (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {"id": 1, "name": "Admin", "slug": "admin"},
    {"id": 2, "name": "User", "slug": "user"}
  ]
}
```

---

#### GET /role/roles

List roles with pagination (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| page_size | int | Page size |
| name | string | Filter by name |
| slug | string | Filter by slug |
| status | int | Filter by status (0: disabled, 1: active) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "Admin",
        "slug": "admin",
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 5,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /role/:id

Get role by ID (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "name": "Admin",
    "slug": "admin",
    "status": 1,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### POST /role

Create role (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string (max 50)",
  "slug": "string (max 50)",
  "status": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### PUT /role/:id

Update role (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string",
  "slug": "string",
  "status": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /role/:id

Delete role (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### GET /role/:id/permission

Get role permissions and menus (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "menus": [
      {"id": 1, "title": "Dashboard", "uri": "/dashboard"}
    ],
    "permissions": [
      {"id": 1, "name": "Article Create", "slug": "article:create"}
    ]
  }
}
```

---

#### PUT /role/:id/permission

Update role permissions (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "menu_ids": [1, 2, 3],
  "permission_ids": [1, 2, 3]
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

### 12. Permission APIs (Requires Permission)

#### GET /permission

List permissions with pagination (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| page_size | int | Page size |
| name | string | Filter by name |
| category | string | Filter by category |
| slug | string | Filter by slug |
| status | int | Filter by status (0: disabled, 1: active) |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "name": "Article Create",
        "category": "article",
        "slug": "article:create",
        "type": "button",
        "http_method": "POST",
        "http_path": "/api/v1/article",
        "sort": 1,
        "status": 1,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 50,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### POST /permission

Create permission (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string (max 50)",
  "category": "string (max 50)",
  "slug": "string (max 50)",
  "type": "string (max 20)",
  "status": 1,
  "http_method": "GET|POST|PUT|DELETE",
  "http_path": "string (max 255)",
  "sort": 1
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### PUT /permission/:id

Update permission (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "name": "string",
  "category": "string",
  "slug": "string",
  "type": "string",
  "status": 1,
  "http_method": "string",
  "http_path": "string",
  "sort": 1
}
```

**Response:**
```json
{
  "code": 200,
 P3 message": "success",
  "data": null
}
```

---

#### DELETE /permission/:id

Delete permission (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### GET /permission/role/:slug

Get permissions by role slug (requires permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {"id": 1, "name": "Article Create", "slug": "article:create"},
    {"id": 2, "name": "Article Delete", "slug": "article:delete"}
  ]
}
```

---

### 13. Message APIs

#### POST /message

Send message (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "receiver_id": 1,
  "content": "string (1-2000 characters)"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

#### GET /message/received

List received messages (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| page_size | int | Page size |
| type | int | Filter by type (1: user, 2: system) |
| is_read | int | Filter by read status (0: unread, 1: read) |
| keyword | string | Search keyword |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "sender_id": 2,
        "sender_username": "sender",
        "content": "Hello!",
        "type": 1,
        "is_read": false,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 20,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /message/sent

List sent messages (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Query Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| page | int | Page number |
| page_size | int | Page size |
| type | int | Filter by type |
| keyword | string | Search keyword |

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "list": [
      {
        "id": 1,
        "receiver_id": 2,
        "receiver_username": "receiver",
        "content": "Hello!",
        "type": 1,
        "is_read": true,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "total": 10,
    "page": 1,
    "page_size": 10
  }
}
```

---

#### GET /message/unread-count

Get unread message count (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "count": 5
  }
}
```

---

#### GET /message/:id

Get message detail (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "sender_id": 2,
    "sender_username": "sender",
    "receiver_id": 1,
    "receiver_username": "receiver",
    "content": "Hello!",
    "type": 1,
    "is_read": false,
    "created_at": "2024-01-01T00:00:00Z"
  }
}
```

---

#### PUT /message/:id/read

Mark message as read (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### PUT /message/read-all

Mark all messages as read (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### DELETE /message/:id

Delete message (requires authentication).

**Headers:**
```
Authorization: Bearer <token>
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": null
}
```

---

#### POST /message/system

Send system message (requires admin permission).

**Headers:**
```
Authorization: Bearer <token>
```

**Request Body:**
```json
{
  "receiver_id": 0,
  "content": "string (1-2000 characters)"
}
```

**Response:**
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1
  }
}
```

---

## Status Codes

| Code | Description |
|------|-------------|
| 200 | Success |
| 400 | Bad Request |
| 401 | Unauthorized |
| 403 | Forbidden |
| 404 | Not Found |
| 500 | Internal Server Error |

---

## Error Code Reference

| Code | Message |
|------|---------|
| 1001 | Invalid username or password |
| 1002 | User already exists |
| 1003 | Email already exists |
| 1004 | Invalid captcha |
| 1005 | Captcha expired |
| 1006 | Token expired |
| 1007 | Invalid token |
| 1008 | User disabled |
| 1009 | Password incorrect |
| 1010 | Email send failed |
| 2001 | Article not found |
| 2002 | No permission to operate |
| 3001 | Comment not found |
| 4001 | Tag not found |
| 4002 | Tag already exists |
| 5001 | Category not found |
| 5002 | Category already exists |
| 6001 | Role not found |
| 6002 | Role already exists |
| 7001 | Permission not found |
| 7002 | Permission already exists |
| 8001 | Menu not found |
| 9001 | User not found |
| 9002 | Invalid old password |

---

## File Upload

All file uploads are served from the `/uploads` directory:

- Avatars: `/uploads/avatars/`
- Articles: `/uploads/articles/`

The API returns relative paths. To access files, prepend the base URL:

```
https://your-domain.com/uploads/avatars/xxx.png
```
