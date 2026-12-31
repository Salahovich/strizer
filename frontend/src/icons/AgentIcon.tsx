import { Bot } from 'lucide-react'
import glyphs from './agentGlyphs.json'

/** The logo of the app an AI agent lives in, or a robot when there is none for it. */
export function AgentIcon({ name, size = 16 }: { name: string; size?: number }) {
  const path = (glyphs as Record<string, string>)[name]
  if (!path) return <Bot size={size} aria-hidden />
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" aria-hidden>
      <path d={path} />
    </svg>
  )
}
