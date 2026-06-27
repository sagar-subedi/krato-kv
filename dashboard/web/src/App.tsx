import { useCallback, useEffect, useRef, useState } from 'react'
import { api } from './api'
import type { CourseState, StageDetail as Detail, RunResult } from './types'
import { StageList } from './components/StageList'
import { StageDetail } from './components/StageDetail'

export default function App() {
  const [state, setState] = useState<CourseState | null>(null)
  const [selected, setSelected] = useState<string>('')
  const [detail, setDetail] = useState<Detail | null>(null)
  const [running, setRunning] = useState(false)
  const [result, setResult] = useState<RunResult | null>(null)
  const [error, setError] = useState<string>('')
  const selectedRef = useRef(selected)
  selectedRef.current = selected

  const refreshState = useCallback(async () => {
    try {
      const s = await api.state()
      setState(s)
      setError('')
      // Pick an initial selection: the current (first unpassed) stage, else the first stage.
      if (!selectedRef.current && s.stages.length) {
        setSelected(s.current || s.stages[0].slug)
      }
    } catch (e) {
      setError(String(e))
    }
  }, [])

  // Initial load + gentle polling (state only) so CLI runs are reflected. No overlap, pauses when
  // the tab is hidden.
  useEffect(() => {
    refreshState()
    const id = setInterval(() => {
      if (document.visibilityState === 'visible') refreshState()
    }, 8000)
    return () => clearInterval(id)
  }, [refreshState])

  // Load detail whenever the selected stage changes. Clear the in-session result.
  useEffect(() => {
    if (!selected) return
    setResult(null)
    let cancelled = false
    api.stage(selected).then((d) => { if (!cancelled) setDetail(d) }).catch((e) => setError(String(e)))
    return () => { cancelled = true }
  }, [selected])

  const onRun = useCallback(async () => {
    if (!selected) return
    setRunning(true)
    setResult(null)
    try {
      const r = await api.run(selected)
      setResult(r)
      await refreshState()                 // reflect unlocked next stage + progress bar
      const d = await api.stage(selected)   // refresh persisted status/output
      setDetail(d)
    } catch (e) {
      setResult({ stage: selected, passed: false, assertions: [{ name: 'run error', passed: false, detail: String(e) }] })
    } finally {
      setRunning(false)
    }
  }, [selected, refreshState])

  const pct = state && state.total ? Math.round((100 * state.passed) / state.total) : 0
  const attemptName = (state?.attempt || '').split(/[\\/]/).pop()
  const currentStage = state?.stages.find((s) => s.slug === selected)

  return (
    <div className="app">
      <header>
        <span className="dot" />
        <h1>KRATO · Build Your Own Distributed KV</h1>
        <div className="progress-wrap">
          {attemptName ? <span className="attempt" title={state?.attempt}>{attemptName}</span> : null}
          <span className="count">{state ? `${state.passed} / ${state.total}` : '– / –'}</span>
          <div className="bar"><i style={{ width: `${pct}%` }} /></div>
        </div>
      </header>

      {error ? <div className="banner">{error}</div> : null}

      <div className="layout">
        {state ? (
          <StageList stages={state.stages} selected={selected} onSelect={setSelected} />
        ) : (
          <nav className="rail"><div className="ext">Loading…</div></nav>
        )}
        <StageDetail
          detail={detail}
          stage={currentStage}
          running={running}
          result={result}
          onRun={onRun}
        />
      </div>
    </div>
  )
}
