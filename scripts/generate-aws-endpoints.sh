# Generate random AWS-like endpoints for SAM local testing (PowerShell version)

# Generate random DocumentDB cluster identifier
$RANDOM_DOCDB_ID = -join ((48..57) + (97..122) | Get-Random -Count 8 | ForEach-Object {[char]$_})
$DOCDB_ENDPOINT = "mongodb://docdb-cluster-$RANDOM_DOCDB_ID.ap-south-1.docdb.amazonaws.com:27017"

# Generate random SendGrid API key format
$RANDOM_SENDGRID_KEY = "SG." + (-join ((48..57) + (65..90) + (97..122) | Get-Random -Count 32 | ForEach-Object {[char]$_}))

Write-Host "# Random AWS-like endpoints for SAM local testing"
Write-Host "`$env:AWS_DOCUMENTDB_ENDPOINT = `"$DOCDB_ENDPOINT`""
Write-Host "`$env:AWS_SENDGRID_API_KEY = `"$RANDOM_SENDGRID_KEY`""
Write-Host ""
Write-Host "# Copy these to your PowerShell session or add to .env.sam file"