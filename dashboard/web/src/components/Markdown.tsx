import ReactMarkdown from 'react-markdown'
import remarkGfm from 'remark-gfm'

// Safe markdown rendering via react-markdown + GFM (tables, etc.). This replaces the old
// hand-rolled parser that could infinite-loop and freeze the page.
export function Markdown({ content }: { content: string }) {
  return (
    <div className="md">
      <ReactMarkdown remarkPlugins={[remarkGfm]}>{content || ''}</ReactMarkdown>
    </div>
  )
}
