$body = @{
    session_id = "SESSION_466015"
    skills = @("Go", "JavaScript", "React")
} | ConvertTo-Json

try {
    $response = Invoke-WebRequest -Uri "http://localhost:9092/api/add-skills" -Method POST -ContentType "application/json" -Body $body
    Write-Host "Response Content:"
    Write-Host $response.Content
} catch {
    Write-Host "Error Status Code: " $_.Exception.Response.StatusCode
    Write-Host "Error Response:"
    Write-Host $_.Exception.Response.Content
}
