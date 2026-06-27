import { useState } from 'react'
import type { StageDetail as Detail, StageView, RunResult } from '../types'
import { Markdown } from './Markdown'
import { ResultsPanel } from './ResultsPanel'
import { StatusPill } from './StatusPill'

interface Props {
  detail: Detail | null
  stage: StageView | undefined
  running: boolean
  result: RunResult | null
  onRun: () => void
}

type Tab = 'description' | 'tests'

export function StageDetail({ detail, stage, running, result, onRun }: Props) {
  const [tab, setTab] = useState<Tab>('description')

  if (!detail || !stage) {
    return <main className="main"><p className="empty">Select a stage to view its instructions.</p></main>
  }

  const locked = detail.status === 'locked'

  return (
    <main className="main">
      <div className="toolbar">
        <StatusPill status={detail.status} />
        <span className="diff">{stage.difficulty}</span>
        <button className="run" disabled={locked || running} onClick={onRun}
          title={locked ? 'Pass earlier stages first' : ''}>
          {running ? <><span className="spin" /> Running…</> : 'Run tests'}
        </button>
      </div>

      <div className="tabs">
        <div className={`tab ${tab === 'description' ? 'active' : ''}`} onClick={() => setTab('description')}>
          Instructions
        </div>
        <div className={`tab ${tab === 'tests' ? 'active' : ''}`} onClick={() => setTab('tests')}>
          Test spec
        </div>
      </div>

      <Markdown content={tab === 'tests' ? detail.tests : detail.description} />

      <ResultsPanel result={result} lastOutput={detail.last_output} />
    </main>
  )
}
