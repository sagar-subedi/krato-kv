export type StageStatus = 'locked' | 'available' | 'passed' | 'failed'

export interface StageView {
  slug: string
  name: string
  extension: string
  ext_name: string
  difficulty: string
  status: StageStatus
}

export interface CourseState {
  course: string
  stages: StageView[]
  total: number
  passed: number
  current: string
  attempt: string
}

export interface StageDetail {
  slug: string
  status: StageStatus
  description: string
  tests: string
  last_output: string
  updated_at: string
}

export interface Assertion {
  name: string
  passed: boolean
  detail?: string
}

export interface RunResult {
  stage: string
  passed: boolean
  skipped?: boolean
  assertions: Assertion[]
  logs?: string
}
