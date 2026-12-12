import React from 'react';
import type { LucideIcon } from 'lucide-react';

export interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  icon?: LucideIcon;
  wrapperClassName?: string;
  rightElement?: React.ReactNode;
  rightElementClassName?: string;
}

const Input = React.forwardRef<HTMLInputElement, InputProps>(
  (
    {
      icon: Icon,
      wrapperClassName = '',
      className = '',
      rightElement,
      rightElementClassName = '',
      ...props
    },
    ref,
  ) => {
    return (
      <div className={`relative group/input ${wrapperClassName}`}>
        {Icon && (
          <Icon
            size={16}
            className="absolute left-3 top-1/2 -translate-y-1/2 text-(--theme-fg-subtle) group-focus-within/input:text-(--theme-fg-accent) transition-colors z-10 pointer-events-none"
          />
        )}
        <input
          ref={ref}
          className={`ui-input w-full py-1.25 ${
            Icon ? 'pl-9' : 'pl-3'
          } ${rightElement ? 'pr-9' : 'pr-3'} ${className}`}
          {...props}
        />
        {rightElement && (
          <div className={`absolute right-3 inset-y-0 flex items-center ${rightElementClassName}`}>
            {rightElement}
          </div>
        )}
      </div>
    );
  },
);

Input.displayName = 'Input';

export default Input;
