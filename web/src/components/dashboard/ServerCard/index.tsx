import RefreshCw from 'lucide-react/dist/esm/icons/refresh-cw';
import FlipCard from '@components/dashboard/FlipCard';
import ServerCardBack from './ServerCardBack';
import ServerCardFront from './ServerCardFront';
import type { NodeProps } from './NodeParts';
import { useNodeDetails } from './useNodeDetails';

function StaticCard(props: NodeProps) {
  const { trigger, onSurfaceClick, details } = useNodeDetails(props);
  return (
    <div className="min-w-0 space-y-2">
      <div onClick={onSurfaceClick} className={props.view.isAlive ? 'cursor-pointer' : ''}>
        <ServerCardFront {...props}>{trigger}</ServerCardFront>
      </div>
      {details && <div className="dashboard-server p-3">{details}</div>}
    </div>
  );
}

export default function ServerCard(props: NodeProps) {
  const { view, layout } = props;
  if (layout.details !== 'flip') return <StaticCard {...props} />;
  return (
    <div className="[content-visibility:auto] [contain-intrinsic-block-size:428px]">
      <FlipCard
        disabled={!view.isAlive}
        front={
          <ServerCardFront {...props}>
            <span className="text-(--theme-border-default) hover:text-(--theme-fg-interactive) transition-colors">
              <RefreshCw size={18} />
            </span>
          </ServerCardFront>
        }
        back={<ServerCardBack view={view} />}
      />
    </div>
  );
}
