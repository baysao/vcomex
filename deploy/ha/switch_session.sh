#!/usr/bin/env bash
# ==============================================================================
# FCom Trading Platform - FIX Session DR Switch Script
# Spec Reference: fcom-disaster-recovery-drp.md (Scenario 3 - FIX Line Outage)
# Usage: ./switch_session.sh --target [PRIMARY|SECONDARY|DR]
# ==============================================================================

set -euo pipefail

TARGET="${1:-SECONDARY}"

echo "[INFO] Initiating FIX Gateway session switchover to ${TARGET}..."

case "${TARGET}" in
    PRIMARY)
        FIX_TARGET_IP="10.100.10.50"
        FIX_TARGET_PORT="9800"
        SESSION_DESC="MXV Primary Leased Line (VNPT)"
        ;;
    SECONDARY)
        FIX_TARGET_IP="10.200.10.50"
        FIX_TARGET_PORT="9800"
        SESSION_DESC="MXV Secondary Backup Leased Line (Viettel)"
        ;;
    DR)
        FIX_TARGET_IP="10.300.10.50"
        FIX_TARGET_PORT="9800"
        SESSION_DESC="MXV Disaster Recovery Gateway (DR Site)"
        ;;
    *)
        echo "[ERROR] Invalid target: ${TARGET}. Allowed: PRIMARY, SECONDARY, DR"
        exit 1
        ;;
esac

echo "[INFO] Target configuration: ${SESSION_DESC} (${FIX_TARGET_IP}:${FIX_TARGET_PORT})"

# If running inside Kubernetes
if command -v kubectl &> /dev/null; then
    echo "[INFO] Updating Kubernetes deployment environment variables..."
    kubectl set env deployment/fcom-fix-gateway -n fcom-prod \
        FIX_TARGET_IP="${FIX_TARGET_IP}" \
        FIX_TARGET_PORT="${FIX_TARGET_PORT}" \
        SESSION_DESCRIPTION="${SESSION_DESC}"
    
    echo "[INFO] Rolling restart of FIX Gateway Pods..."
    kubectl rollout restart deployment/fcom-fix-gateway -n fcom-prod
    kubectl rollout status deployment/fcom-fix-gateway -n fcom-prod --timeout=60s
    echo "[SUCCESS] FIX Session switchover completed successfully."
else
    echo "[WARN] kubectl not found. Exporting environment variables for standalone mode:"
    export FIX_TARGET_IP="${FIX_TARGET_IP}"
    export FIX_TARGET_PORT="${FIX_TARGET_PORT}"
    echo "[SUCCESS] Configuration exported."
fi
