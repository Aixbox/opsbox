# OpsBox 完整构建脚本
# 构建 Wails 桌面应用和 sshctl CLI 工具

Write-Host "===========================================" -ForegroundColor Cyan
Write-Host "  OpsBox 完整构建" -ForegroundColor Cyan
Write-Host "===========================================" -ForegroundColor Cyan
Write-Host ""

# 1. 构建 Wails 桌面应用
Write-Host "[1/2] 构建 Wails 桌面应用..." -ForegroundColor Yellow
wails build
if ($LASTEXITCODE -ne 0) {
    Write-Host "✗ Wails 构建失败" -ForegroundColor Red
    exit 1
}
Write-Host "✓ Wails 应用构建成功" -ForegroundColor Green
Write-Host ""

# 2. 构建 sshctl CLI 工具
Write-Host "[2/2] 构建 sshctl CLI 工具..." -ForegroundColor Yellow
go build -o build/bin/sshctl.exe ./cmd/sshctl
if ($LASTEXITCODE -ne 0) {
    Write-Host "✗ sshctl 构建失败" -ForegroundColor Red
    exit 1
}
Write-Host "✓ sshctl CLI 构建成功" -ForegroundColor Green
Write-Host ""

# 显示构建结果
Write-Host "===========================================" -ForegroundColor Cyan
Write-Host "  构建完成!" -ForegroundColor Green
Write-Host "===========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "构建产物:" -ForegroundColor Yellow
Get-ChildItem build/bin -Filter *.exe | ForEach-Object {
    $size = [math]::Round($_.Length / 1MB, 2)
    Write-Host "  • $($_.Name) ($size MB)" -ForegroundColor White
}
Write-Host ""
Write-Host "运行方式:" -ForegroundColor Yellow
Write-Host "  桌面应用: .\build\bin\opsbox.exe" -ForegroundColor White
Write-Host "  CLI 工具: .\build\bin\sshctl.exe" -ForegroundColor White
