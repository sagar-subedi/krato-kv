import type { CourseState, StageDetail, RunResult } from './types'

async function getJSON<T>(url: string): Promise<T> {
  const res = await fetch(url)
  if (!res.ok) throw new Error(`${url} → ${res.status}`)
  return res.json() as Promise<T>
}

export const api = {
  state: () => getJSON<CourseState>('/api/state'),
  stage: (slug: string) => getJSON<StageDetail>(`/api/stage/${slug}`),
  run: async (slug: string): Promise<RunResult> => {
    const res = await fetch(`/api/run/${slug}`, { method: 'POST' })
    if (!res.ok) throw new Error(`run ${slug} → ${res.status}: ${await res.text()}`)
    return res.json() as Promise<RunResult>
  },
}
