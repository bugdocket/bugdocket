import { useEditor, EditorContent } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import { Markdown } from '@tiptap/markdown'
import { useEffect } from 'react'
import { Button } from '@/components/ui/button'

// MarkdownEditor is a small WYSIWYG for the marks Linear stores as Markdown:
// bold, italic, lists, inline code, code block, and links.
export function MarkdownEditor({
  value,
  onChange,
}: {
  value: string
  onChange: (markdown: string) => void
}) {
  const editor = useEditor({
    immediatelyRender: true,
    extensions: [
      StarterKit.configure({
        heading: false,
        blockquote: false,
        strike: false,
        horizontalRule: false,
        link: { openOnClick: false, autolink: false },
      }),
      Markdown,
    ],
    content: value,
    contentType: 'markdown',
    editorProps: {
      attributes: {
        role: 'textbox',
        'aria-label': 'Description',
        'aria-multiline': 'true',
        class: 'min-h-36 px-3 py-2 text-sm outline-none',
      },
    },
    onUpdate: ({ editor }) => onChange(editor.getMarkdown()),
  })

  useEffect(() => {
    if (!editor) return
    if (editor.getMarkdown() === value) return
    editor.commands.setContent(value, { contentType: 'markdown', emitUpdate: false })
  }, [editor, value])

  function chain() {
    return editor?.chain().focus()
  }

  return (
    <div className="grid gap-1.5">
      <div className="flex flex-wrap gap-1">
        <Button type="button" size="sm" variant="outline" onClick={() => chain()?.toggleBold().run()}>
          B
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={() => chain()?.toggleItalic().run()}>
          I
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={() => chain()?.toggleBulletList().run()}>
          •
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={() => chain()?.toggleOrderedList().run()}>
          1.
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={() => chain()?.toggleCode().run()}>
          {'<>'}
        </Button>
        <Button type="button" size="sm" variant="outline" onClick={() => chain()?.toggleCodeBlock().run()}>
          {'```'}
        </Button>
        <Button
          type="button"
          size="sm"
          variant="outline"
          onClick={() => {
            const href = window.prompt('Link URL')
            if (!href) return
            chain()?.extendMarkRange('link').setLink({ href }).run()
          }}
        >
          Link
        </Button>
      </div>
      <div className="rounded-md border border-input bg-card focus-within:ring-2 focus-within:ring-ring [&_.ProseMirror_a]:underline [&_.ProseMirror_ol]:list-decimal [&_.ProseMirror_ol]:pl-5 [&_.ProseMirror_ul]:list-disc [&_.ProseMirror_ul]:pl-5 [&_pre]:overflow-x-auto [&_pre]:rounded-md [&_pre]:bg-muted [&_pre]:p-2">
        <EditorContent editor={editor} />
      </div>
    </div>
  )
}
