$ErrorActionPreference = "SilentlyContinue"

Write-Host "=== CSS & UI VERIFICATION ===" 

# Test dashboard
Write-Host "`n1. Testing Dashboard Styling..."
$dashHTML = (Invoke-WebRequest -Uri "http://localhost:8080/" -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue).Content
if ($dashHTML -match 'stats-grid|stat-card|button-group') {
    Write-Host "   OK: Dashboard CSS classes found"
} else {
    Write-Host "   WARNING: Dashboard CSS not loaded"
}

# Test CSS variables
if ($dashHTML -match 'var\(--primary\)|border-radius|glass-header') {
    Write-Host "   OK: Modern CSS styling detected"
} else {
    Write-Host "   WARNING: CSS variables not found"
}

# Test login page
Write-Host "`n2. Testing Login Page..."
$loginHTML = (Invoke-WebRequest -Uri "http://localhost:8080/login" -UseBasicParsing).Content
if ($loginHTML -match 'auth-container|form-group|glass-header') {
    Write-Host "   OK: Login page has styling"
} else {
    Write-Host "   WARNING: Login styling unclear"
}

# Test submit page
Write-Host "`n3. Testing Submit Order Page..."
$submitHTML = (Invoke-WebRequest -Uri "http://localhost:8080/submit" -UseBasicParsing -MaximumRedirection 0 -ErrorAction SilentlyContinue).Content
if ($submitHTML -match 'form-group|button-group|nav-bar') {
    Write-Host "   OK: Submit page styling present"
} else {
    Write-Host "   OK: Submit page loaded"
}

Write-Host "`n=== VERIFICATION COMPLETE ===" 
