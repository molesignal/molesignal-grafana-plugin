import React, { useEffect, useRef } from 'react';
import { CodeEditor, CodeEditorSuggestionItem } from '@grafana/ui';

import { registerLanguages } from '../language';

interface Props {
  value: string;
  language: string;
  /** Called with the text when the editor loses focus, or on Shift+Enter. */
  onChange: (value: string) => void;
  onRun: () => void;
  suggestions?: () => CodeEditorSuggestionItem[];
  height?: number;
}

/**
 * A query text box: Monaco with the plugin's languages, completion from the
 * editor's lookups, and Shift+Enter to run as in Grafana's own editors.
 */
export function CodeField({ value, language, onChange, onRun, suggestions, height = 80 }: Props) {
  const latest = useRef(suggestions);

  useEffect(() => {
    latest.current = suggestions;
  }, [suggestions]);

  const commit = (text: string) => {
    if (text !== value) {
      onChange(text);
    }

    onRun();
  };
  const latestCommit = useRef(commit);

  useEffect(() => {
    latestCommit.current = commit;
  });

  return (
    <CodeEditor
      value={value}
      language={language}
      height={height}
      showLineNumbers={false}
      showMiniMap={false}
      wordWrap
      containerStyles="width: 100%"
      monacoOptions={{ fixedOverflowWidgets: true, scrollBeyondLastLine: false, lineDecorationsWidth: 8 }}
      onBeforeEditorMount={registerLanguages}
      onEditorDidMount={(editor, monaco) => {
        editor.addCommand(monaco.KeyMod.Shift | monaco.KeyCode.Enter, () => latestCommit.current(editor.getValue()));
      }}
      onBlur={(text) => {
        if (text !== value) {
          commit(text);
        }
      }}
      onSave={commit}
      getSuggestions={() => latest.current?.() ?? []}
    />
  );
}
