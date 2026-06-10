Write-Host 'Starting URL Shortener stack with Docker Compose...'
cd $PSScriptRoot
docker compose up --build
