[CmdletBinding()]
param(
    [string]$SshTarget = "tencent-vps"
)

$ErrorActionPreference = "Stop"
$remoteCommand = "cd /home/ubuntu/chatio-hub && git pull --ff-only origin main && bash scripts/deploy.sh"

& ssh $SshTarget $remoteCommand
if ($LASTEXITCODE -ne 0) {
    throw "ChatioHub 服务器部署失败，SSH 退出码: $LASTEXITCODE"
}
