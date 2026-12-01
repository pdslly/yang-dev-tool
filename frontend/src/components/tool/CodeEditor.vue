<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { EditorView, basicSetup } from 'codemirror'
import { EditorState, Compartment } from '@codemirror/state'
import { placeholder as cmPlaceholder } from '@codemirror/view'
import { json } from '@codemirror/lang-json'
import { xml } from '@codemirror/lang-xml'
import { sql } from '@codemirror/lang-sql'
import { yaml } from '@codemirror/lang-yaml'
import { oneDark } from '@codemirror/theme-one-dark'

const props = withDefaults(
  defineProps<{
    modelValue: string
    language?: 'json' | 'xml' | 'sql' | 'yaml' | 'plain'
    readonly?: boolean
    placeholder?: string
  }>(),
  {
    language: 'plain',
    readonly: false,
    placeholder: '',
  }
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
}>()

const containerRef = ref<HTMLDivElement | null>(null)
let view: EditorView | null = null
const langCompartment = new Compartment()
const readonlyCompartment = new Compartment()

function getLangExtension(lang: string) {
  switch (lang) {
    case 'json':
      return json()
    case 'xml':
      return xml()
    case 'sql':
      return sql()
    case 'yaml':
      return yaml()
    default:
      return []
  }
}

const customTheme = EditorView.theme({
  '&': {
    height: '100%',
    backgroundColor: 'var(--input-bg)',
    color: 'var(--text-primary)',
    fontSize: '0.875rem',
  },
  '.cm-scroller': {
    overflow: 'auto',
    fontFamily: '"Cascadia Code", "JetBrains Mono", "Fira Code", Consolas, monospace',
  },
  '.cm-gutters': {
    backgroundColor: 'var(--card-bg)',
    color: 'var(--text-muted)',
    borderRight: '1px solid var(--border)',
  },
  '.cm-activeLineGutter': {
    backgroundColor: 'var(--icon-bg)',
  },
  '&.cm-focused': {
    outline: 'none',
  },
})

onMounted(() => {
  if (!containerRef.value) return

  const state = EditorState.create({
    doc: props.modelValue,
    extensions: [
      basicSetup,
      oneDark,
      customTheme,
      langCompartment.of(getLangExtension(props.language)),
      readonlyCompartment.of(EditorState.readOnly.of(props.readonly)),
      props.placeholder ? cmPlaceholder(props.placeholder) : [],
      EditorView.updateListener.of((update) => {
        if (update.docChanged) {
          const val = update.state.doc.toString()
          if (val !== props.modelValue) {
            emit('update:modelValue', val)
          }
        }
      }),
    ],
  })

  view = new EditorView({
    state,
    parent: containerRef.value,
  })
})

watch(
  () => props.modelValue,
  (newVal) => {
    if (!view) return
    const current = view.state.doc.toString()
    if (newVal !== current) {
      view.dispatch({
        changes: { from: 0, to: current.length, insert: newVal },
      })
    }
  }
)

watch(
  () => props.language,
  (newLang) => {
    if (!view) return
    view.dispatch({
      effects: langCompartment.reconfigure(getLangExtension(newLang)),
    })
  }
)

watch(
  () => props.readonly,
  (ro) => {
    if (!view) return
    view.dispatch({
      effects: readonlyCompartment.reconfigure(EditorState.readOnly.of(ro)),
    })
  }
)

onUnmounted(() => {
  view?.destroy()
  view = null
})
</script>

<template>
  <div
    ref="containerRef"
    class="w-full h-full min-h-[200px] rounded-md border border-[var(--border)] overflow-hidden bg-[var(--input-bg)]"
  />
</template>
