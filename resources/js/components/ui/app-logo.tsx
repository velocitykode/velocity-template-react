import { Link } from '@inertiajs/react';
import { useId } from 'react';

interface AppLogoProps {
  /** icon = the mark, full = the word, responsive = the mark on phones and the word from lg */
  variant?: 'icon' | 'full' | 'responsive';
  /** Size - drives the height */
  size?: 'sm' | 'md' | 'lg' | 'xl';
  /** Link to homepage */
  href?: string;
  /** Additional classes */
  className?: string;
  /** Use the dark panel's colors, whatever the theme */
  onDarkSurface?: boolean;
}

/** Heights in pixels. They are attributes of the svg, so the logo takes its room before the CSS is there. */
const heights = {
  sm: { icon: 16, full: 20 },
  md: { icon: 20, full: 24 },
  lg: { icon: 24, full: 28 },
  xl: { icon: 28, full: 34 },
} as const;

/** The letters of "Velocity" as outlines, so no font is needed. Each is 555 units wide. */
const letters = [
  'M206,0L25,730L180,730L281,269Q286,245 294,208Q301,171 305,145Q309,171 315,208Q321,245 326,270L424,730L575,730L396,0Z',
  'M301,-10Q228,-10 174,18Q119,45 90,94Q60,144 60,210L60,340Q60,406 90,456Q119,505 174,532Q228,560 301,560Q374,560 428,532Q481,505 510,456Q540,406 540,340L540,238L203,238L203,210Q203,158 228,134Q252,110 301,110Q333,110 357,120Q381,130 385,150L532,150Q516,78 453,34Q390,-10 301,-10ZM203,340L203,327L397,329L397,342Q397,393 374,421Q350,449 301,449Q252,449 228,420Q203,391 203,340Z',
  'M395,0Q337,0 293,24Q249,49 224,93Q200,137 200,195L200,595L25,595L25,730L350,730L350,200Q350,171 366,153Q383,135 410,135L565,135L565,0Z',
  'M300,-10Q227,-10 173,18Q119,45 90,94Q60,144 60,210L60,340Q60,406 90,456Q119,505 173,532Q227,560 300,560Q374,560 428,532Q481,505 510,456Q540,406 540,340L540,210Q540,144 510,94Q481,45 428,18Q374,-10 300,-10ZM300,120Q344,120 367,144Q390,167 390,210L390,340Q390,384 367,407Q344,430 300,430Q257,430 234,407Q210,384 210,340L210,210Q210,167 234,144Q257,120 300,120Z',
  'M309,-10Q236,-10 181,18Q126,45 96,94Q66,144 66,210L66,340Q66,407 96,456Q126,505 181,532Q236,560 309,560Q418,560 483,505Q548,450 552,355L406,355Q403,390 376,410Q350,430 309,430Q264,430 240,407Q216,384 216,340L216,210Q216,167 240,144Q264,120 309,120Q350,120 376,140Q403,159 406,195L552,195Q548,100 483,45Q418,-10 309,-10Z',
  'M70,0L70,135L252,135L252,415L90,415L90,550L402,550L402,135L560,135L560,0Z',
  'M355,0Q271,0 223,48Q175,96 175,180L175,415L27,415L27,550L175,550L175,705L325,705L325,550L540,550L540,415L325,415L325,185Q325,163 336,149Q348,135 370,135L535,135L535,0Z',
  'M156,-180L231,27L24,550L180,550L269,310Q279,283 290,248Q300,213 304,182Q308,213 317,248Q326,283 336,310L419,550L576,550L313,-180Z',
];

interface DrawingProps {
  height: number;
  /** Text color class of the letters */
  ink: string;
  /** Text color class of the dot */
  dot: string;
}

/** The word "Velocity". The dot of its i has two cuts that show what is behind it. */
function Wordmark({ height, ink, dot }: DrawingProps) {
  const id = useId();

  return (
    <svg
      viewBox="0 0 4480 1158"
      width={Math.round((height * 4480) / 1158)}
      height={height}
      role="img"
      aria-label="Velocity"
      className="shrink-0"
    >
      <mask id={id} maskUnits="userSpaceOnUse" x="2800" y="550" width="500" height="450">
        <circle cx="3015" cy="773" r="165" fill="#fff" />
        <path d="M2751,784 L3086,784 L3133,850 L2797,850 Z" />
        <path d="M2751,695 L3059,695 L3075,761 L2797,761 Z" />
      </mask>
      <g transform="translate(20 958) scale(1 -1)" fill="currentColor">
        <g className={ink}>
          {letters.map((d, i) => (
            <path key={i} transform={`translate(${i * 555} 0)`} d={d} />
          ))}
        </g>
        <circle className={dot} cx="3015" cy="773" r="165" mask={`url(#${id})`} />
      </g>
    </svg>
  );
}

/** The dot of the i alone. */
function Mark({ height, dot }: Omit<DrawingProps, 'ink'>) {
  const id = useId();

  return (
    <svg
      viewBox="-100 -100 200 200"
      width={height}
      height={height}
      role="img"
      aria-label="Velocity"
      className="shrink-0"
    >
      <mask id={id} maskUnits="userSpaceOnUse" x="-100" y="-100" width="200" height="200">
        <circle r="100" fill="#fff" />
        <path d="M-160,11 L43,11 L66,43 L-138,43 Z" />
        <path d="M-160,-43 L26,-43 L34,-11 L-138,-11 Z" />
      </mask>
      <g transform="scale(1 -1)">
        <circle className={dot} fill="currentColor" r="100" mask={`url(#${id})`} />
      </g>
    </svg>
  );
}

export function AppLogo({
  variant = 'responsive',
  size = 'md',
  href = '/',
  className = '',
  onDarkSurface = false,
}: AppLogoProps) {
  const ink = onDarkSurface ? 'text-panel-fg' : 'text-fg';
  const dot = onDarkSurface ? 'text-panel-phosphor' : 'text-phosphor';

  const mark = <Mark height={heights[size].icon} dot={dot} />;
  const word = <Wordmark height={heights[size].full} ink={ink} dot={dot} />;

  const logoContent =
    variant === 'icon' ? (
      mark
    ) : variant === 'full' ? (
      word
    ) : (
      <>
        <span className="lg:hidden">{mark}</span>
        <span className="hidden lg:inline">{word}</span>
      </>
    );

  if (href) {
    return (
      <Link href={href} className={`inline-flex items-center ${className}`}>
        {logoContent}
      </Link>
    );
  }
  return <div className={`inline-flex items-center ${className}`}>{logoContent}</div>;
}
