import StarterKit from '@tiptap/starter-kit'
import { Markdown } from '@tiptap/markdown'

const allowedProtocols = new Set(['http:', 'https:', 'mailto:'])

export function allowedMarkdownHref(href: string) {
  try {
    return allowedProtocols.has(new URL(href).protocol)
  } catch {
    return false
  }
}

export function markdownExtensions(openOnClick: boolean) {
  return [
    StarterKit.configure({
      heading: false,
      blockquote: false,
      strike: false,
      horizontalRule: false,
      link: {
        openOnClick,
        autolink: false,
        protocols: ['http', 'https', 'mailto'],
        HTMLAttributes: { rel: 'noreferrer', target: '_blank' },
      },
    }),
    Markdown,
  ]
}
