---
name: Urban Veracity
colors:
  surface: '#131313'
  surface-dim: '#131313'
  surface-bright: '#393939'
  surface-container-lowest: '#0e0e0e'
  surface-container-low: '#1c1b1b'
  surface-container: '#201f1f'
  surface-container-high: '#2a2a2a'
  surface-container-highest: '#353534'
  on-surface: '#e5e2e1'
  on-surface-variant: '#bfc9c1'
  inverse-surface: '#e5e2e1'
  inverse-on-surface: '#313030'
  outline: '#8a938c'
  outline-variant: '#404943'
  surface-tint: '#95d4b3'
  primary: '#95d4b3'
  on-primary: '#003824'
  primary-container: '#2d6a4f'
  on-primary-container: '#a8e7c5'
  inverse-primary: '#2c694e'
  secondary: '#a7c8ff'
  on-secondary: '#003060'
  secondary-container: '#1e477b'
  on-secondary-container: '#92b7f1'
  tertiary: '#ffb3b3'
  on-tertiary: '#541f22'
  tertiary-container: '#8d4d4e'
  on-tertiary-container: '#ffcfce'
  error: '#ffb4ab'
  on-error: '#690005'
  error-container: '#93000a'
  on-error-container: '#ffdad6'
  primary-fixed: '#b1f0ce'
  primary-fixed-dim: '#95d4b3'
  on-primary-fixed: '#002114'
  on-primary-fixed-variant: '#0e5138'
  secondary-fixed: '#d5e3ff'
  secondary-fixed-dim: '#a7c8ff'
  on-secondary-fixed: '#001c3b'
  on-secondary-fixed-variant: '#1e477b'
  tertiary-fixed: '#ffdad9'
  tertiary-fixed-dim: '#ffb3b3'
  on-tertiary-fixed: '#390b0e'
  on-tertiary-fixed-variant: '#6f3537'
  background: '#131313'
  on-background: '#e5e2e1'
  surface-variant: '#353534'
typography:
  display-lg:
    fontFamily: Inter
    fontSize: 32px
    fontWeight: '600'
    lineHeight: 40px
    letterSpacing: -0.02em
  headline-md:
    fontFamily: Inter
    fontSize: 24px
    fontWeight: '600'
    lineHeight: 32px
    letterSpacing: -0.01em
  headline-sm:
    fontFamily: Inter
    fontSize: 20px
    fontWeight: '500'
    lineHeight: 28px
  body-lg:
    fontFamily: Inter
    fontSize: 16px
    fontWeight: '400'
    lineHeight: 24px
  body-md:
    fontFamily: Inter
    fontSize: 14px
    fontWeight: '400'
    lineHeight: 20px
  label-md:
    fontFamily: Inter
    fontSize: 12px
    fontWeight: '500'
    lineHeight: 16px
    letterSpacing: 0.05em
  headline-md-mobile:
    fontFamily: Inter
    fontSize: 22px
    fontWeight: '600'
    lineHeight: 28px
rounded:
  sm: 0.125rem
  DEFAULT: 0.25rem
  md: 0.375rem
  lg: 0.5rem
  xl: 0.75rem
  full: 9999px
spacing:
  unit: 4px
  xs: 4px
  sm: 8px
  md: 16px
  lg: 24px
  xl: 32px
  gutter: 12px
  margin-mobile: 16px
  margin-desktop: 48px
---

## Brand & Style

The design system is centered on the concept of "The Curated Truth." It targets discerning urbanites who value signal over noise. The aesthetic is a fusion of **Modern Minimalism** and **Refined Glassmorphism**, prioritizing clarity and high-end utility.

The emotional response should be one of quiet confidence and reliability. By utilizing a restrained palette and high-quality typography, the UI recedes to let urban data and map-based discovery take center stage. It avoids the frenetic energy of social media, opting instead for a professional, almost institutional authority that feels premium and trustworthy.

## Colors

The palette is strictly dark-mode first. The foundation is a **Deep Charcoal (#121212)**, which provides a non-distracting canvas for map textures and photography.

- **Primary (Consensus Emerald):** A muted, deep emerald used to signify verification and truth. It is restrained, not neon.
- **Secondary (Slate Blue):** Used for navigation cues and professional touchpoints, grounding the UI in a corporate-yet-modern feel.
- **Surface Strategy:** We use layered grays rather than pure black to create depth. Surfaces are defined by low-contrast borders rather than shadows.
- **Functional Accents:** Status indicators for "Verified On-site" use the Primary Emerald with high legibility.

## Typography

This design system utilizes **Inter** for its global versatility and neutral, systematic character, ensuring excellent legibility for CJK (Chinese, Japanese, Korean) characters through high-quality fallback integration with system fonts like PingFang SC.

The hierarchy is clinical and structured. 
- **Headlines:** Medium to semi-bold weights with tight letter-spacing for a modern, architectural feel.
- **Body Text:** Generous line-height (1.5x) to prevent visual fatigue in information-dense discovery views.
- **Labels:** Used for metadata (distance, opening hours), often in uppercase with slight tracking to differentiate from interactive body text.

## Layout & Spacing

The layout is **Mobile-First** and relies on a fluid grid with safe margins. 

- **Grid:** On mobile, a 4-column grid is used; on desktop/tablet, a 12-column grid.
- **Rhythm:** An 8pt linear scale governs all padding and margins. 
- **Map View:** The map is the primary backplane. Overlays (search bars, detail cards) use a floating model with consistent 16px margins from the screen edges.
- **Padding:** High-end feel is achieved through generous internal padding within cards and modal headers, avoiding "cramped" data displays.

## Elevation & Depth

This design system rejects heavy shadows in favor of **Tonal Layering** and **Glassmorphism**.

1.  **Level 0 (Base):** The map or the deep charcoal background.
2.  **Level 1 (Surface):** Secondary containers with a subtle #1E1E1E fill and 1px #FFFFFF (8% opacity) border.
3.  **Level 2 (Floating):** Elements like the search bar and floating action buttons use a glassmorphic effect: `backdrop-filter: blur(20px)` with a semi-transparent dark tint (`rgba(18, 18, 18, 0.7)`).
4.  **Interaction:** Depth is communicated through color shifts (slightly lighter gray on tap) rather than "lifting" the element with shadows.

## Shapes

The shape language is **Soft but Precise**. 

- **Standard Radius:** 4px (0.25rem) for functional elements like input fields and small buttons.
- **Large Radius:** 8px (0.5rem) for cards and bottom sheets to feel approachable but remain professional.
- **Strictness:** Circular "pill" shapes are reserved exclusively for status badges (e.g., "Verified"). Rectilinear shapes with soft corners maintain a sophisticated, architectural aesthetic.

## Components

- **Search Bar:** A floating glassmorphic element at the top of the viewport. No heavy borders; use a subtle internal search icon and placeholder text in `text-secondary`.
- **Verified Status:** A small badge using the Primary Emerald background with white `label-md` text. It must feel like a "seal of approval."
- **Cards:** No shadows. Use a 1px `border_subtle` and a solid `surface_hex` background. Imagery should have a 4px corner radius.
- **Buttons:**
    - **Primary:** Solid `primary_color_hex` with white text. No gradients.
    - **Ghost:** Transparent background with a `border_subtle`. Used for secondary actions.
- **Lists:** Clean dividers using `border_subtle`. High contrast between the title (`text-primary`) and the metadata (`text-secondary`).
- **Map Overlays:** Bottom sheets for location details should have a clear "grab handle" and use maximum backdrop blur to maintain legibility over complex map textures.
- **Input Fields:** Minimalist under-filled or subtly boxed styles. Focus state is indicated by a 1px primary emerald border.