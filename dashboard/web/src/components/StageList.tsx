import type { StageView } from '../types'
import { StatusPill } from './StatusPill'

interface Props {
  stages: StageView[]
  selected: string
  onSelect: (slug: string) => void
}

// Left rail: stages grouped by extension (base track first), each with a status pill.
export function StageList({ stages, selected, onSelect }: Props) {
  const groups: { title: string; items: StageView[] }[] = []
  for (const s of stages) {
    const title = s.extension ? s.ext_name : 'Base · Single-Node Store'
    const last = groups[groups.length - 1]
    if (!last || last.title !== title) groups.push({ title, items: [s] })
    else last.items.push(s)
  }

  return (
    <nav className="rail">
      {groups.map((g) => (
        <div key={g.title}>
          <div className="ext">{g.title}</div>
          {g.items.map((s) => (
            <div
              key={s.slug}
              className={`stage ${s.status === 'locked' ? 'locked' : ''} ${
                s.slug === selected ? 'active' : ''
              }`}
              onClick={() => onSelect(s.slug)}
            >
              <span className="name">{s.name}</span>
              <StatusPill status={s.status} />
            </div>
          ))}
        </div>
      ))}
    </nav>
  )
}
