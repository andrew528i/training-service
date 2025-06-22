## Admin Area

### User Sign In

```bash
curl -X POST http:/localhost:8888/api/v1/admin/user/sign-in -H "Content-Type: application/json" -d '{"login": "admin", "password": "+SfVVS5Qngs="}' | jq
```

### User Verify Token

```bash
curl -X GET http:/localhost:8888/api/v1/admin/user/verify -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA" | jq
```

### User Refresh Token

```bash
curl -X POST http:/localhost:8888/api/v1/admin/user/refresh -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA" -d '{"refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA"}' | jq
```

### User Get List

```bash
curl -X GET http:/localhost:8888/api/v1/admin/user/ -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA" -d '{"refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA"}' | jq
```

### User Get One

```bash
curl -X GET http:/localhost:8888/api/v1/admin/user/9893cc2e-b5d4-4d22-ada7-3fbf9884fb78 -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA" | jq
```

### User Update

```bash
curl -X PUT "http://localhost:8888/api/v1/admin/user/9893cc2e-b5d4-4d22-ada7-3fbf9884fb78" -H "Content-Type: application/json"  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA" -d '{"username":"admin"}'
```

### User Create

```bash
curl -X POST "http://localhost:8888/api/v1/admin/user" -H "Content-Type: application/json" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiI5ODkzY2MyZS1iNWQ0LTRkMjItYWRhNy0zZmJmOTg4NGZiNzgiLCJleHAiOjE3NTA2MTEyMDgsImlhdCI6MTc1MDU4MjQwOH0.2KNVpkGbXLS8RDEV0WpxN6WRche9NB_-Y77ki0rZSnA" -d '{"username":"newuser123","password":"securepassword","email":"newuser@example.com"}'
```

---

## Client Area

```bash
curl -X POST http:/localhost:8888/api/v1/client/sign-in -H "Content-Type: application/json" -d '{"external_id": "testing"}' | jq
```