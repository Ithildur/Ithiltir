import React from 'react';
import type { LucideIcon } from 'lucide-react';

export type ButtonVariant =
  'primary' | 'secondary' | 'danger' | 'ghost' | 'plain' | 'icon' | 'iconDanger';
type ButtonSize = 'md' | 'none';

interface Props extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant;
  size?: ButtonSize;
  icon?: LucideIcon;
}

const sizeClass: Record<ButtonSize, string> = {
  md: 'px-3 py-[5px] text-sm leading-5',
  none: '',
};

const variantClass: Record<ButtonVariant, string> = {
  primary: 'ui-button-primary',
  secondary: 'ui-button-secondary',
  danger: 'ui-button-danger',
  ghost: 'ui-button-ghost',
  plain: '',
  icon: 'btn-icon',
  iconDanger: 'btn-icon-danger',
};

const Button: React.FC<Props> = ({
  children,
  variant = 'primary',
  size = 'md',
  icon: Icon,
  className = '',
  type = 'button',
  ...props
}) => {
  const isIconVariant = variant === 'icon' || variant === 'iconDanger';
  const classes = isIconVariant
    ? [variantClass[variant], className].filter(Boolean).join(' ')
    : `ui-button ${sizeClass[size]} ${variantClass[variant]} ${className}`;

  return (
    <button type={type} className={classes} {...props}>
      {Icon && <Icon size={16} />}
      {children}
    </button>
  );
};

export default Button;
