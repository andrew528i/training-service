## Admin area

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

