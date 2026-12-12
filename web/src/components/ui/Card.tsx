import React from 'react';

type CardVariant = 'default' | 'panel' | 'summaryStrip';
type CardElement = 'div' | 'section';

interface Props extends React.HTMLAttributes<HTMLElement> {
  children: React.ReactNode;
  className?: string;
  variant?: CardVariant;
  as?: CardElement;
}

const variantClass: Record<CardVariant, string> = {
  default: 'ui-card',
  panel: 'ui-card ui-card-panel',
  summaryStrip: 'ui-card ui-card-strip',
};

const Card: React.FC<Props> = ({
  children,
  className = '',
  variant = 'default',
  as: Component = 'div',
  ...props
}) => (
  <Component className={`${variantClass[variant]} ${className}`} {...props}>
    {children}
  </Component>
);

export default Card;
