import type { StageStatus } from '../types'

const LABELS: Record<StageStatus, string> = {
  locked: 'locked',
  available: 'available',
  passed: 'passed',
  failed: 'failed',
}

export function StatusPill({ status }: { status: StageStatus }) {
  return <span className={`pill ${status}`}>{LABELS[status]}</span>
}
