import React from 'react';
import ChevronDown from 'lucide-react/dist/esm/icons/chevron-down';
import ChevronRight from 'lucide-react/dist/esm/icons/chevron-right';
import { ModalHeader } from '@components/ui/Modal';
import { useI18n } from '@i18n';
import { NodeDetails } from './ServerCardBack';
import type { NodeProps } from './NodeParts';

export function useNodeDetails({ view, layout, onPageChange }: NodeProps) {
  const { t } = useI18n();
  const [open, setOpen] = React.useState(false);
  const dialog = React.useRef<HTMLDialogElement>(null);
  const id = React.useId();
  const inline = layout.details === 'expand';
  const label = t('node_details', { name: view.hostname });
  if (open && !view.isAlive) setOpen(false);
  const expanded = open && view.isAlive;
  const page = layout.details === 'page';
  const toggle = () => (page ? onPageChange(view.id) : setOpen((current) => !current));
  React.useLayoutEffect(() => {
    if (expanded && dialog.current) dialog.current.showModal();
  }, [expanded]);
  const onSurfaceClick = (event: React.MouseEvent) => {
    const target = event.target as Element;
    if (
      view.isAlive &&
      !target.closest('a, button, dialog, [role="button"], canvas, [data-slot="node-details"]')
    )
      toggle();
  };
  const content = expanded && (
    <div className="node-details" data-slot="node-details" id={id}>
      <NodeDetails view={view} />
    </div>
  );
  const trigger = view.isAlive && (
    <>
      <button
        type="button"
        aria-label={label}
        title={label}
        aria-expanded={inline ? expanded : undefined}
        aria-controls={inline && expanded ? id : undefined}
        aria-haspopup={inline || page ? undefined : 'dialog'}
        onClick={toggle}
        className="ui-focus-ring icon-ghost"
      >
        {inline ? (
          <ChevronDown size={18} className={expanded ? 'rotate-180' : ''} />
        ) : (
          <ChevronRight size={18} />
        )}
      </button>
      {!inline && expanded && (
        <dialog
          ref={dialog}
          className="ui-modal node-dialog"
          data-placement={layout.details}
          aria-label={label}
          onClose={() => setOpen(false)}
          onClick={(event) => {
            if (event.target !== event.currentTarget) return;
            const rect = event.currentTarget.getBoundingClientRect();
            if (
              event.clientX < rect.left ||
              event.clientX > rect.right ||
              event.clientY < rect.top ||
              event.clientY > rect.bottom
            )
              event.currentTarget.close();
          }}
        >
          <div className="flex max-h-full flex-col">
            <ModalHeader
              title={<span className="wrap-anywhere">{view.hostname}</span>}
              onClose={() => dialog.current?.close()}
            />
            <div className="overflow-y-auto p-4">{content}</div>
          </div>
        </dialog>
      )}
    </>
  );
  return { trigger, onSurfaceClick, details: inline && content };
}
