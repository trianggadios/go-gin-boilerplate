# Paginator Package

The `pkg/paginator` package provides a comprehensive pagination solution for HTTP requests in the Go Gin Boilerplate application. It offers flexible pagination functionality with support for both GET and POST requests, automatic URL generation for page navigation, and standardized pagination responses.

## Overview

This package simplifies the implementation of pagination in REST APIs by providing:

- **HTTP Request Integration**: Seamless integration with `net/http` requests
- **Flexible Page Calculation**: Automatic calculation of pages, offsets, and navigation
- **URL Generation**: Automatic generation of pagination URLs for navigation
- **Standardized Response**: Consistent pagination response format
- **Form and JSON Support**: Works with both form data and JSON requests
- **Template Integration**: Ready-to-use template functions for frontend pagination

## Package Structure

```
pkg/paginator/
├── paginator.go    # Main paginator implementation
└── README.md       # This documentation
```

## Types

### Core Types

```go
type Paginator struct {
    Request     *http.Request  // HTTP request for parameter extraction
    PerPageNums int           // Number of items per page
    MaxPages    int           // Maximum number of pages (optional)
    
    // Internal fields
    nums      int64    // Total number of items
    pageRange []int    // Cached page range for navigation
    pageNums  int      // Total number of pages
    page      int      // Current page number
    pageKey   string   // Query parameter name for page
}
```

### Response Types

```go
type WrapPaginationStd struct {
    Data PaginationStd `json:"pagination"`
}

type PaginationStd struct {
    Limit    int   `json:"limit"`     // Items per page
    NextPage bool  `json:"next_page"` // Has next page
    Page     int   `json:"page"`      // Current page number
    PrevPage bool  `json:"prev_page"` // Has previous page
    Total    int64 `json:"total"`     // Total number of items
}
```

## Functions

### Constructor

#### `NewPaginator(req *http.Request, limit int, nums int64, pageKey string, page ...int) *Paginator`

Creates a new paginator instance.

**Parameters**:
- `req`: HTTP request object
- `limit`: Number of items per page (defaults to 10 if <= 0)
- `nums`: Total number of items
- `pageKey`: Query parameter name for page number
- `page`: Optional page number for POST requests

**Returns**: Configured paginator instance

**Example**:
```go
// For GET requests
paginator := paginator.NewPaginator(req, 20, totalCount, "page")

// For POST requests with explicit page
paginator := paginator.NewPaginator(req, 20, totalCount, "page", 2)
```

### Page Information

#### `Page() int`

Returns the current page number. Automatically extracts from request parameters.

**Features**:
- Supports both form data and JSON requests
- Automatically bounds page number within valid range
- Defaults to page 1 if invalid or missing

**Example**:
```go
currentPage := paginator.Page()
fmt.Printf("Current page: %d", currentPage)
```

#### `PageNums() int`

Returns the total number of pages.

**Features**:
- Automatically calculated based on total items and per-page limit
- Respects MaxPages setting if configured
- Cached for performance

**Example**:
```go
totalPages := paginator.PageNums()
fmt.Printf("Total pages: %d", totalPages)
```

#### `Nums() int64`

Returns the total number of items.

**Example**:
```go
total := paginator.Nums()
fmt.Printf("Total items: %d", total)
```

#### `SetNums(nums int64)`

Updates the total number of items and recalculates pagination.

**Example**:
```go
paginator.SetNums(150) // Update total count
```

### Navigation

#### `HasPrev() bool`

Returns true if there's a previous page available.

**Example**:
```go
if paginator.HasPrev() {
    fmt.Println("Previous page available")
}
```

#### `HasNext() bool`

Returns true if there's a next page available.

**Example**:
```go
if paginator.HasNext() {
    fmt.Println("Next page available")
}
```

#### `HasPages() bool`

Returns true if pagination is needed (more than one page).

**Example**:
```go
if paginator.HasPages() {
    // Show pagination controls
}
```

#### `IsActive(page int) bool`

Returns true if the given page is the current active page.

**Example**:
```go
for _, p := range paginator.Pages() {
    if paginator.IsActive(p) {
        fmt.Printf("Page %d is active", p)
    }
}
```

### URL Generation

#### `PageLink(page int) string`

Returns the URL for a specific page number.

**Features**:
- Preserves existing query parameters
- Removes page parameter for page 1
- URL encodes parameters properly

**Example**:
```go
url := paginator.PageLink(3)
// Returns: "/users?search=john&page=3"
```

#### `PageLinkPrev() string`

Returns the URL for the previous page.

**Example**:
```go
if paginator.HasPrev() {
    prevURL := paginator.PageLinkPrev()
    fmt.Printf("Previous page URL: %s", prevURL)
}
```

#### `PageLinkNext() string`

Returns the URL for the next page.

**Example**:
```go
if paginator.HasNext() {
    nextURL := paginator.PageLinkNext()
    fmt.Printf("Next page URL: %s", nextURL)
}
```

#### `PageLinkFirst() string`

Returns the URL for the first page.

**Example**:
```go
firstURL := paginator.PageLinkFirst()
```

#### `PageLinkLast() string`

Returns the URL for the last page.

**Example**:
```go
lastURL := paginator.PageLinkLast()
```

### Page Range

#### `Pages() []int`

Returns a smart range of page numbers for navigation.

**Features**:
- Returns up to 9 pages for navigation
- Intelligently selects range based on current page
- Optimized for user experience

**Logic**:
- If near end (page >= pageNums-4): Shows last 9 pages
- If in middle (page >= 5): Shows current page ±4
- If at beginning: Shows first 9 pages

**Example**:
```go
pages := paginator.Pages()
for _, page := range pages {
    fmt.Printf("Page %d available for navigation", page)
}
```

### Database Integration

#### `Offset() int`

Returns the database offset for the current page.

**Example**:
```go
offset := paginator.Offset()
limit := paginator.PerPageNums

// Use with database queries
db.Offset(offset).Limit(limit).Find(&users)
```

### Response Generation

#### `PaginationResponse() WrapPaginationStd`

Returns standardized pagination response structure.

**Example**:
```go
response := paginator.PaginationResponse()
// Returns:
// {
//   "pagination": {
//     "limit": 20,
//     "next_page": true,
//     "page": 2,
//     "prev_page": true,
//     "total": 150
//   }
// }
```

#### `PaginationResponseMap() map[string]any`

Returns pagination response as a map for flexible JSON serialization.

**Example**:
```go
paginationData := paginator.PaginationResponseMap()
```

## Usage Examples

### Basic REST API Pagination

```go
func (h *userHandler) GetUsers(c *gin.Context) {
    // Get query parameters
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    search := c.Query("search")

    // Get total count from database
    var total int64
    query := h.db.Model(&entity.User{})
    if search != "" {
        query = query.Where("name ILIKE ?", "%"+search+"%")
    }
    query.Count(&total)

    // Create paginator
    paginator := paginator.NewPaginator(c.Request, limit, total, "page")

    // Query with pagination
    var users []entity.User
    query.Offset(paginator.Offset()).
          Limit(paginator.PerPageNums).
          Find(&users)

    // Build response
    response := gin.H{
        "data": users,
    }
    
    // Add pagination info
    paginationData := paginator.PaginationResponseMap()
    for k, v := range paginationData {
        response[k] = v
    }

    c.JSON(http.StatusOK, response)
}
```

### Advanced Repository Integration

```go
type UserRepository interface {
    GetUsers(ctx context.Context, req *GetUsersRequest) (*GetUsersResponse, error)
}

type GetUsersRequest struct {
    Page   int    `json:"page" form:"page"`
    Limit  int    `json:"limit" form:"limit"`
    Search string `json:"search" form:"search"`
    Status string `json:"status" form:"status"`
}

type GetUsersResponse struct {
    Users      []entity.User          `json:"data"`
    Pagination paginator.PaginationStd `json:"pagination"`
}

func (r *userRepository) GetUsers(ctx context.Context, req *GetUsersRequest) (*GetUsersResponse, error) {
    // Build base query
    query := r.db.WithContext(ctx).Model(&entity.User{})
    
    // Apply filters
    if req.Search != "" {
        query = query.Where("name ILIKE ? OR email ILIKE ?", 
            "%"+req.Search+"%", "%"+req.Search+"%")
    }
    if req.Status != "" {
        query = query.Where("status = ?", req.Status)
    }

    // Get total count
    var total int64
    if err := query.Count(&total).Error; err != nil {
        return nil, err
    }

    // Create HTTP request for paginator (in real scenario, pass from handler)
    httpReq, _ := http.NewRequest("GET", "", nil)
    q := httpReq.URL.Query()
    q.Set("page", strconv.Itoa(req.Page))
    httpReq.URL.RawQuery = q.Encode()

    // Create paginator
    p := paginator.NewPaginator(httpReq, req.Limit, total, "page")

    // Apply pagination to query
    var users []entity.User
    if err := query.Offset(p.Offset()).
                   Limit(p.PerPageNums).
                   Find(&users).Error; err != nil {
        return nil, err
    }

    return &GetUsersResponse{
        Users:      users,
        Pagination: p.PaginationResponse().Data,
    }, nil
}
```

### Gin Handler with Complete Pagination

```go
func (h *userHandler) GetUsers(c *gin.Context) {
    // Parse request parameters
    var req GetUsersRequest
    if err := c.ShouldBindQuery(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Set defaults
    if req.Limit <= 0 {
        req.Limit = 10
    }
    if req.Page <= 0 {
        req.Page = 1
    }

    // Get users with pagination from repository
    response, err := h.userRepo.GetUsers(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    // Create paginator for URL generation
    p := paginator.NewPaginator(c.Request, req.Limit, response.Pagination.Total, "page")

    // Enhanced response with navigation URLs
    c.JSON(http.StatusOK, gin.H{
        "data":       response.Users,
        "pagination": response.Pagination,
        "links": gin.H{
            "first": p.PageLinkFirst(),
            "last":  p.PageLinkLast(),
            "prev":  p.PageLinkPrev(),
            "next":  p.PageLinkNext(),
        },
    })
}
```

### Template Integration (HTML Views)

```go
func (h *userHandler) GetUsersHTML(c *gin.Context) {
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    
    // Get total count
    var total int64
    h.db.Model(&entity.User{}).Count(&total)
    
    // Create paginator
    p := paginator.NewPaginator(c.Request, limit, total, "page")
    
    // Get users
    var users []entity.User
    h.db.Offset(p.Offset()).Limit(p.PerPageNums).Find(&users)
    
    // Render template with pagination
    c.HTML(http.StatusOK, "users.html", gin.H{
        "users":     users,
        "paginator": p,
    })
}
```

**HTML Template Example**:
```html
<!-- users.html -->
<div class="pagination">
    {{if .paginator.HasPrev}}
        <a href="{{.paginator.PageLinkPrev}}" class="btn">← Previous</a>
    {{end}}
    
    {{range $index, $page := .paginator.Pages}}
        <a href="{{$.paginator.PageLink $page}}" 
           class="btn {{if $.paginator.IsActive $page}}active{{end}}">
            {{$page}}
        </a>
    {{end}}
    
    {{if .paginator.HasNext}}
        <a href="{{.paginator.PageLinkNext}}" class="btn">Next →</a>
    {{end}}
</div>
```

### POST Request Pagination

```go
func (h *userHandler) SearchUsers(c *gin.Context) {
    var req struct {
        Page   int    `json:"page"`
        Limit  int    `json:"limit"`
        Query  string `json:"query"`
        Filter string `json:"filter"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // Build search query
    query := h.db.Model(&entity.User{})
    if req.Query != "" {
        query = query.Where("name ILIKE ?", "%"+req.Query+"%")
    }
    if req.Filter != "" {
        query = query.Where("status = ?", req.Filter)
    }

    // Get total count
    var total int64
    query.Count(&total)

    // Create paginator for POST request
    p := paginator.NewPaginator(c.Request, req.Limit, total, "page", req.Page)

    // Get results
    var users []entity.User
    query.Offset(p.Offset()).Limit(p.PerPageNums).Find(&users)

    c.JSON(http.StatusOK, gin.H{
        "data":       users,
        "pagination": p.PaginationResponse().Data,
    })
}
```

## Configuration Examples

### Custom Page Size Limits

```go
func createPaginatorWithLimits(req *http.Request, requestedLimit int, total int64) *paginator.Paginator {
    // Enforce limits
    const (
        minLimit = 1
        maxLimit = 100
        defaultLimit = 10
    )

    limit := requestedLimit
    if limit <= 0 {
        limit = defaultLimit
    }
    if limit < minLimit {
        limit = minLimit
    }
    if limit > maxLimit {
        limit = maxLimit
    }

    p := paginator.NewPaginator(req, limit, total, "page")
    p.MaxPages = 1000 // Prevent excessive pagination
    
    return p
}
```

### Multiple Pagination Instances

```go
func (h *dashboardHandler) GetDashboard(c *gin.Context) {
    // Users pagination
    var userTotal int64
    h.db.Model(&entity.User{}).Count(&userTotal)
    userPaginator := paginator.NewPaginator(c.Request, 5, userTotal, "user_page")

    // Posts pagination  
    var postTotal int64
    h.db.Model(&entity.Post{}).Count(&postTotal)
    postPaginator := paginator.NewPaginator(c.Request, 10, postTotal, "post_page")

    // Get paginated results
    var users []entity.User
    h.db.Offset(userPaginator.Offset()).Limit(userPaginator.PerPageNums).Find(&users)

    var posts []entity.Post
    h.db.Offset(postPaginator.Offset()).Limit(postPaginator.PerPageNums).Find(&posts)

    c.JSON(http.StatusOK, gin.H{
        "users": gin.H{
            "data":       users,
            "pagination": userPaginator.PaginationResponse().Data,
        },
        "posts": gin.H{
            "data":       posts,
            "pagination": postPaginator.PaginationResponse().Data,
        },
    })
}
```

## Error Handling

### Robust Pagination with Error Handling

```go
func (h *userHandler) GetUsersWithErrorHandling(c *gin.Context) {
    limit, err := strconv.Atoi(c.DefaultQuery("limit", "10"))
    if err != nil || limit <= 0 {
        limit = 10
    }
    if limit > 100 {
        limit = 100 // Prevent abuse
    }

    page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
    if err != nil || page <= 0 {
        page = 1
    }

    // Get total with error handling
    var total int64
    if err := h.db.Model(&entity.User{}).Count(&total).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count users"})
        return
    }

    // Create paginator
    p := paginator.NewPaginator(c.Request, limit, total, "page")

    // Validate page bounds
    if page > p.PageNums() && p.PageNums() > 0 {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": fmt.Sprintf("Page %d does not exist. Maximum page is %d", page, p.PageNums()),
        })
        return
    }

    // Get users with error handling
    var users []entity.User
    if err := h.db.Offset(p.Offset()).Limit(p.PerPageNums).Find(&users).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch users"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "data":       users,
        "pagination": p.PaginationResponse().Data,
    })
}
```

## Performance Considerations

### Efficient Count Queries

```go
func (r *userRepository) GetUsersOptimized(ctx context.Context, req *GetUsersRequest) (*GetUsersResponse, error) {
    // Use estimated count for large datasets
    var total int64
    
    if req.Search == "" && req.Status == "" {
        // Use table stats for simple queries (PostgreSQL)
        row := r.db.Raw("SELECT reltuples::BIGINT FROM pg_class WHERE relname = 'users'").Row()
        row.Scan(&total)
    } else {
        // Use exact count for filtered queries
        query := r.db.WithContext(ctx).Model(&entity.User{})
        if req.Search != "" {
            query = query.Where("name ILIKE ?", "%"+req.Search+"%")
        }
        if req.Status != "" {
            query = query.Where("status = ?", req.Status)
        }
        query.Count(&total)
    }

    p := paginator.NewPaginator(httpReq, req.Limit, total, "page")
    
    // Continue with pagination...
}
```

## Testing

### Unit Test Examples

```go
func TestNewPaginator(t *testing.T) {
    req, _ := http.NewRequest("GET", "/?page=2&limit=20", nil)
    req.ParseForm()
    
    p := paginator.NewPaginator(req, 20, 100, "page")
    
    assert.Equal(t, 20, p.PerPageNums)
    assert.Equal(t, int64(100), p.Nums())
    assert.Equal(t, 2, p.Page())
    assert.Equal(t, 5, p.PageNums()) // 100/20 = 5 pages
}

func TestPaginationCalculations(t *testing.T) {
    req, _ := http.NewRequest("GET", "/?page=3", nil)
    req.ParseForm()
    
    p := paginator.NewPaginator(req, 10, 25, "page")
    
    assert.Equal(t, 3, p.PageNums())  // ceil(25/10) = 3
    assert.Equal(t, 20, p.Offset())   // (3-1)*10 = 20
    assert.True(t, p.HasPrev())       // Page 3 has previous
    assert.False(t, p.HasNext())      // Page 3 is last page
}
```

## Best Practices

1. **Always validate input parameters**
2. **Set reasonable limits on page size**
3. **Use database indexes for efficient counting**
4. **Consider estimated counts for large datasets**
5. **Handle edge cases (empty results, invalid pages)**
6. **Provide consistent pagination response format**
7. **Include navigation URLs for better UX**
8. **Cache total counts when possible**
