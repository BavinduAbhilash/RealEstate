import { useState } from 'react';
import {
  ArrowRight,
  ArrowUpRight,
  BadgeCheck,
  AlertTriangle,
  Bath,
  BedDouble,
  Building2,
  Check,
  Home,
  Landmark,
  LoaderCircle,
  MapPin,
  Maximize2,
  Play,
  Search,
  ShieldCheck,
  Sparkles,
  Video,
  WalletCards
} from 'lucide-react';
import type { AppLanguage, PropertyListing } from '../types';
import { translations } from '../data/translations';
import { formatLKR } from './SharedComponents';
import { WalkEstateHeroVisual } from '../../../shared/WalkEstateBrand';

interface LandingPageProps {
  currentLang: AppLanguage;
  featuredListings: PropertyListing[];
  onNavigateToSearch: () => void;
  onNavigateToDetails: (id: string) => void;
  onNavigateToListProperty: () => void;
  onNavigateToPricing: () => void;
  onNavigateToTour: (tourId: string) => void;
}

const discoveryPaths = [
  { label: 'Buy a home', detail: 'Verified homes and apartments', icon: Home },
  { label: 'Find a rental', detail: 'Direct-owner monthly rentals', icon: Building2 },
  { label: 'Discover land', detail: 'Residential and investment plots', icon: Landmark }
];

export function LandingPage({
  currentLang,
  featuredListings,
  onNavigateToSearch,
  onNavigateToDetails,
  onNavigateToListProperty,
  onNavigateToPricing,
  onNavigateToTour
}: LandingPageProps) {
  const t = translations[currentLang] || translations.en;
  const [calculatorPrice, setCalculatorPrice] = useState(35_000_000);
  const savedCommission = calculatorPrice * 0.03;
  const tourListings = featuredListings
    .filter(listing => listing.walkTourEnabled || listing.walkTourStatus === 'processing')
    .slice(0, 6);

  const headline = currentLang === 'si'
    ? <>දේපළක් සොයන්න. <span>ඇතුළට ඇවිදින්න.</span> අයිතිකරු සමඟ සෘජුව කතා කරන්න.</>
    : currentLang === 'ta'
      ? <>ஒரு வீட்டைக் கண்டறியுங்கள். <span>உள்ளே நடக்கவும்.</span> உரிமையாளரிடம் நேரடியாகப் பேசவும்.</>
      : <>Find a home. <span>Walk inside.</span> Talk to the owner.</>;

  return (
    <div className="walk-landing">
      <section className="we-landing-hero">
        <div className="we-landing-hero-grid">
          <div className="we-landing-hero-copy">
            <div className="we-eyebrow"><Sparkles size={14} /> Sri Lanka&apos;s first walkable property marketplace</div>
            <h1>{headline}</h1>
            <p className="we-hero-copy">
              Explore verified properties through immersive AI tours, compare the facts that matter, and connect directly without broker pressure or hidden commissions.
            </p>
            <div className="we-hero-actions">
              <button className="we-primary-button we-hero-primary" onClick={onNavigateToSearch}>
                Explore properties <ArrowRight size={16} />
              </button>
              <button className="we-secondary-button we-hero-secondary" onClick={onNavigateToListProperty}>
                List your property <ArrowUpRight size={16} />
              </button>
            </div>
            <div className="we-hero-proof">
              <span><ShieldCheck size={15} /> Identity checked</span>
              <span><BadgeCheck size={15} /> Owner direct</span>
              <span><Video size={15} /> Walkable in 3D</span>
            </div>
          </div>
          <WalkEstateHeroVisual />
        </div>

        <div className="we-quick-search">
          <div className="we-quick-search-main">
            <Search size={20} />
            <button onClick={onNavigateToSearch} aria-label="Search by location or property type">
              <span>Where would you like to live?</span>
              <small>Try Colombo 07, Malabe, apartment, or land</small>
            </button>
          </div>
          <button className="we-search-submit" onClick={onNavigateToSearch}>Search homes <ArrowRight size={15} /></button>
          <div className="we-popular-searches">
            <span>Popular now</span>
            {['Colombo', 'Malabe', 'Kandy', 'Beachfront'].map(area => (
              <button key={area} onClick={onNavigateToSearch}>{area}</button>
            ))}
          </div>
        </div>
      </section>

      <section className="we-signal-strip" aria-label="WalkEstate marketplace signals">
        <div><strong>{featuredListings.length}+</strong><span>direct listings</span></div>
        <div><strong>3%</strong><span>typical commission saved</span></div>
        <div><strong>24h</strong><span>AI tour turnaround</span></div>
        <div><strong>3</strong><span>languages supported</span></div>
      </section>

      <section className="we-landing-section we-discovery-section">
        <header className="we-section-heading">
          <div>
            <span className="we-section-kicker">Start with your goal</span>
            <h2>A shorter path to the right property.</h2>
          </div>
          <p>Clear choices, useful filters, and the full property story before anyone asks for your phone number.</p>
        </header>
        <div className="we-discovery-grid">
          {discoveryPaths.map(({ label, detail, icon: Icon }, index) => (
            <button key={label} className="we-discovery-card" onClick={onNavigateToSearch}>
              <span className="we-card-index">0{index + 1}</span>
              <span className="we-discovery-icon"><Icon size={22} /></span>
              <span><strong>{label}</strong><small>{detail}</small></span>
              <ArrowUpRight size={18} />
            </button>
          ))}
        </div>
      </section>

      <section className="we-featured-section">
        <div className="we-landing-section">
          <header className="we-section-heading we-section-heading-light">
            <div>
              <span className="we-section-kicker">Featured walkable homes</span>
              <h2>Visit before you visit.</h2>
            </div>
            <button className="we-secondary-button" onClick={onNavigateToSearch}>See all {featuredListings.length} properties <ArrowRight size={15} /></button>
          </header>

          <div className="we-featured-grid">
            {tourListings.map((property, index) => (
              <article className={`we-property-card ${index === 0 ? 'we-property-card-featured' : ''}`} key={property.id}>
                <button className="we-property-media" onClick={() => onNavigateToDetails(property.id)} aria-label={`View ${property.title}`}>
                  <img src={property.images[0]} alt={property.title} referrerPolicy="no-referrer" />
                  <span className="we-media-scrim" />
                  <span className="we-media-topline">
                    <span className="we-tour-pill">
                      {property.walkTourStatus === 'processing'
                        ? <><LoaderCircle size={11} className="animate-spin" /> 3D scan processing</>
                        : property.walkTourStatus === 'quality_failed'
                          ? <><AlertTriangle size={11} /> Failed quality review</>
                          : <><Play size={11} fill="currentColor" /> AI walkable tour</>}
                    </span>
                    {property.verifiedOwner && <span className="we-verified-pill"><BadgeCheck size={12} /> Verified</span>}
                  </span>
                  <span className="we-media-bottomline">
                    <span><MapPin size={13} /> {property.location.area}, {property.location.city}</span>
                    <span>{property.images.length} photos</span>
                  </span>
                </button>

                <div className="we-property-body">
                  <div className="we-property-title-row">
                    <div>
                      <span>{property.type} · {property.saleOrRent}</span>
                      <h3>{property.title}</h3>
                    </div>
                    <strong>{formatLKR(property.priceLKR)}</strong>
                  </div>
                  <div className="we-property-facts">
                    {property.bedrooms && <span><BedDouble size={15} /> {property.bedrooms} beds</span>}
                    {property.bathrooms && <span><Bath size={15} /> {property.bathrooms} baths</span>}
                    <span>
                      <Maximize2 size={14} />
                      {property.floorAreaSqFt
                        ? `${property.floorAreaSqFt} sqft`
                        : property.landSizePerches
                          ? `${property.landSizePerches} perch`
                          : 'Details pending'}
                    </span>
                  </div>
                  <div className="we-property-actions">
                    <button onClick={() => onNavigateToDetails(property.id)}>View property</button>
                    <button
                      className="we-property-tour-button"
                      onClick={() => property.walkTourStatus === 'processing'
                        ? onNavigateToDetails(property.id)
                        : property.walkTourUrl && onNavigateToTour(property.walkTourUrl)}
                    >
                      {property.walkTourStatus === 'processing'
                        ? 'View scan status'
                        : property.walkTourStatus === 'quality_failed'
                          ? 'Open comparison'
                          : 'Walk in 3D'}
                      {property.walkTourStatus === 'processing'
                        ? <LoaderCircle size={13} className="animate-spin" />
                        : property.walkTourStatus === 'quality_failed'
                          ? <AlertTriangle size={13} />
                          : <Play size={13} fill="currentColor" />}
                    </button>
                  </div>
                </div>
              </article>
            ))}
          </div>
        </div>
      </section>

      <section className="we-landing-section we-saving-section">
        <div className="we-saving-copy">
          <span className="we-section-kicker">See the difference</span>
          <h2>Keep your property value instead of losing it to commission.</h2>
          <p>{t.savingCalculatorSub} Move the price to see what a typical 3% broker fee can cost.</p>
          <div className="we-saving-points">
            <span><Check size={15} /> One transparent platform fee</span>
            <span><Check size={15} /> Unlimited direct buyer conversations</span>
            <span><Check size={15} /> No percentage taken at sale</span>
          </div>
          <button className="we-secondary-button" onClick={onNavigateToPricing}>Compare simple plans <ArrowRight size={15} /></button>
        </div>

        <div className="we-calculator-card">
          <div className="we-calculator-head">
            <span><WalletCards size={18} /> Commission saving</span>
            <small>Based on a typical 3% fee</small>
          </div>
          <div className="we-calculator-price">
            <span>Property value</span>
            <strong>{formatLKR(calculatorPrice)}</strong>
          </div>
          <input
            type="range"
            min={5_000_000}
            max={150_000_000}
            step={500_000}
            value={calculatorPrice}
            onChange={event => setCalculatorPrice(Number(event.target.value))}
            aria-label="Property price"
          />
          <div className="we-calculator-range"><span>Rs. 5M</span><span>Rs. 150M</span></div>
          <div className="we-saving-result">
            <span>You could keep</span>
            <strong>{formatLKR(savedCommission)}</strong>
            <small>in your family, business, or next home.</small>
          </div>
        </div>
      </section>

      <section className="we-process-section">
        <div className="we-landing-section">
          <header className="we-section-heading">
            <div>
              <span className="we-section-kicker">For property owners</span>
              <h2>Every room captured. One connected home.</h2>
            </div>
            <p>Use a recent phone and follow the guided room-and-floor capture so no space disappears during reconstruction.</p>
          </header>
          <ol className="we-process-grid">
            {[
              ['Cover every room', 'Use 0.5×, keep lights on, and record three slow loops—centre, upward, and downward.'],
              ['Connect every floor', 'Keep recording through doors, halls, landings, and stairs so the full route stays aligned.'],
              ['Pass the quality gate', 'Every declared area must be present, recognizable, and browser-navigable before publication.'],
              ['Meet serious buyers', 'Buyers arrive informed and contact you directly when they are ready.']
            ].map(([title, copy], index) => (
              <li key={title}>
                <span>0{index + 1}</span>
                <h3>{title}</h3>
                <p>{copy}</p>
              </li>
            ))}
          </ol>
        </div>
      </section>

      <section className="we-landing-section we-trust-section">
        <div className="we-trust-copy">
          <span className="we-section-kicker">Confidence at every step</span>
          <h2>Property decisions feel better when the evidence is visible.</h2>
          <p>WalkEstate places verification, documents, floor information, owner identity, and tour quality where buyers can actually use them.</p>
        </div>
        <div className="we-trust-list">
          {[
            ['Owner identity checks', 'Phone and identity signals appear on every verified listing.'],
            ['Document status, explained', 'See whether deeds, survey plans, and legal reviews are uploaded.'],
            ['Direct, privacy-aware contact', 'Exact coordinates stay protected until both sides are ready.']
          ].map(([title, copy], index) => (
            <div key={title}><span>0{index + 1}</span><div><strong>{title}</strong><p>{copy}</p></div></div>
          ))}
        </div>
      </section>

      <section className="we-final-cta">
        <span className="we-cta-grid" aria-hidden="true" />
        <div>
          <span className="we-section-kicker">Your next move</span>
          <h2>Ready to walk into what&apos;s next?</h2>
          <p>Discover a property worth visiting, or give buyers a better way to experience yours.</p>
        </div>
        <div className="we-final-actions">
          <button className="we-final-primary" onClick={onNavigateToSearch}>Find a property <Search size={15} /></button>
          <button className="we-final-secondary" onClick={onNavigateToListProperty}>List with WalkEstate <ArrowUpRight size={15} /></button>
        </div>
      </section>
    </div>
  );
}
