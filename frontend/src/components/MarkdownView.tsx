import { useEditor, EditorContent } from '@tiptap/react'
import { markdownExtensions } from '@/components/markdown'

// MarkdownView renders stored comment Markdown with the same marks as MarkdownEditor.
export function MarkdownView({ value }: { value: string }) {
  const editor = useEditor({
    immediatelyRender: true,
    editable: false,
    extensions: markdownExtensions(true),
    content: value,
    contentType: 'markdown',
    editorProps: {
      attributes: {
        class: 'text-sm outline-none [&_a]:underline [&_ol]:list-decimal [&_ol]:pl-5 [&_ul]:list-disc [&_ul]:pl-5 [&_pre]:overflow-x-auto [&_pre]:rounded-md [&_pre]:bg-muted [&_pre]:p-2',
      },
    },
  })

  return <EditorContent editor={editor} />
}
