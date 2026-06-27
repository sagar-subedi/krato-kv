import type { RunResult } from '../types'

interface Props {
  result: RunResult | null
  lastOutput?: string
}

// Shows the latest test run: per-assertion pass/fail and captured node logs. Falls back to the
// persisted "last run" text when the stage hasn't been run this session.
export function ResultsPanel({ result, lastOutput }: Props) {
  if (!result) {
    if (!lastOutput) return null
    return (
      <div className="results">
        <div className="res-head dim">Last run</div>
        <pre className="logs">{lastOutput}</pre>
      </div>
    )
  }

  if (result.skipped) {
    return (
      <div className="results">
        <div className="res-head accent">Not yet automated</div>
        <pre className="logs">{result.logs}</pre>
      </div>
    )
  }

  return (
    <div className="results">
      <div className={`res-head ${result.passed ? 'ok' : 'no'}`}>
        {result.passed ? '✓ Passed' : '✗ Failed'}
      </div>
      {result.assertions?.map((a, i) => (
        <div className="assert" key={i}>
          <span className={`mark ${a.passed ? 'ok' : 'no'}`}>{a.passed ? '✓' : '✗'}</span>
          <span>{a.name}</span>
          {!a.passed && a.detail ? <span className="detail">— {a.detail}</span> : null}
        </div>
      ))}
      {result.logs ? <pre className="logs">{result.logs}</pre> : null}
    </div>
  )
}
