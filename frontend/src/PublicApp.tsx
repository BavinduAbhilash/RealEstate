import { useEffect, useState } from 'react';
import {
  ArrowRight,
  Building2,
  Globe2,
  Lock,
  Menu,
  ShieldCheck,
  Sparkles,
  X
} from 'lucide-react';
import { mockLeads, mockListings, mockPayments, mockTourJobs } from '@reference/data/mockData';
import { LanguageSwitcher } from '@reference/components/SharedComponents';
import { LandingPage } from '@reference/components/LandingPage';
import { SearchPage } from '@reference/components/SearchPage';
import { DetailsPage } from '@reference/components/DetailsPage';
import { TourViewerPage } from '@reference/components/TourViewerPage';
import { OwnerDashboard } from '@reference/components/OwnerDashboard';
import { PricingPage } from '@reference/components/PricingPage';
import { WalkEstateLoader, WalkEstateLogo } from '../shared/WalkEstateBrand';
import type {
  AppLanguage,
  Lead,
  LeadStatus,
  ListingStatus,
  PlatformPayment,
  PropertyListing,
  TourJob,
  TourJobStatus
} from '@reference/types';

type PublicRoute = 'home' | 'search' | 'details' | 'tour' | 'pricing' | 'owner_dashboard';

const publicRoutes: PublicRoute[] = ['home', 'search', 'details', 'tour', 'pricing', 'owner_dashboard'];

function readPublicLocation(): { route: PublicRoute; propertyId: string } {
  const params = new URLSearchParams(window.location.hash.replace(/^#/, ''));
  const requestedRoute = params.get('view') as PublicRoute | null;
  return {
    route: requestedRoute && publicRoutes.includes(requestedRoute) ? requestedRoute : 'home',
    propertyId: params.get('property') || 'prop-1'
  };
}

function writePublicLocation(route: PublicRoute, propertyId: string) {
  const params = new URLSearchParams({ view: route });
  if (route === 'details' || route === 'tour') {
    params.set('property', propertyId);
  }
  window.history.pushState({}, '', `${window.location.pathname}${window.location.search}#${params.toString()}`);
}

export default function PublicApp() {
  const [initialLocation] = useState(readPublicLocation);
  const [listings, setListings] = useState<PropertyListing[]>(mockListings);
  const [tourJobs, setTourJobs] = useState<TourJob[]>(mockTourJobs);
  const [leads, setLeads] = useState<Lead[]>(mockLeads);
  const [payments, setPayments] = useState<PlatformPayment[]>(mockPayments);
  const [currentLang, setCurrentLang] = useState<AppLanguage>('en');
  const [activeRoute, setActiveRoute] = useState<PublicRoute>(initialLocation.route);
  const [selectedPropertyId, setSelectedPropertyId] = useState(initialLocation.propertyId);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [isBooting, setIsBooting] = useState(true);

  const adminPanelUrl = import.meta.env.VITE_ADMIN_PANEL_URL || 'http://127.0.0.1:3002';

  useEffect(() => {
    const timer = window.setTimeout(() => setIsBooting(false), 1050);
    return () => window.clearTimeout(timer);
  }, []);

  useEffect(() => {
    if (activeRoute !== 'tour') {
      window.scrollTo({ top: 0, behavior: 'smooth' });
    }
  }, [activeRoute]);

  useEffect(() => {
    const handleHistoryNavigation = () => {
      const location = readPublicLocation();
      setActiveRoute(location.route);
      setSelectedPropertyId(location.propertyId);
      setMobileMenuOpen(false);
    };
    window.addEventListener('popstate', handleHistoryNavigation);
    return () => window.removeEventListener('popstate', handleHistoryNavigation);
  }, []);

  const navigate = (route: PublicRoute) => {
    setActiveRoute(route);
    setMobileMenuOpen(false);
    writePublicLocation(route, selectedPropertyId);
  };

  const openProperty = (id: string) => {
    setSelectedPropertyId(id);
    setActiveRoute('details');
    setMobileMenuOpen(false);
    writePublicLocation('details', id);
  };

  const openTour = (tourId: string) => {
    const tourProperty = listings.find(listing => listing.walkTourUrl === tourId);
    if (tourProperty) {
      setSelectedPropertyId(tourProperty.id);
      writePublicLocation('tour', tourProperty.id);
    } else {
      writePublicLocation('tour', selectedPropertyId);
    }
    setActiveRoute('tour');
    setMobileMenuOpen(false);
  };

  const handleAddListing = (newListing: PropertyListing) => {
    setListings(previous => [newListing, ...previous]);
  };

  const handleUpdateListingStatus = (id: string, status: ListingStatus) => {
    setListings(previous => previous.map(listing => (listing.id === id ? { ...listing, status } : listing)));
  };

  const handleAddTourJob = (newJob: TourJob) => {
    setTourJobs(previous => [newJob, ...previous]);
  };

  const handleUpdateTourJob = (id: string, status: TourJobStatus, progress: number, error?: string) => {
    setTourJobs(previous => previous.map(job => {
      if (job.id !== id) {
        return job;
      }

      const updated = { ...job, status, progressPercentage: progress };
      if (error) {
        updated.errorMessage = error;
      }

      if (status === 'Published') {
        setListings(current => current.map(listing => (
          listing.id === job.propertyId
            ? { ...listing, walkTourEnabled: true, walkTourUrl: `${job.propertyId}-tour` }
            : listing
        )));
      }

      return updated;
    }));
  };

  const handleAddLead = (leadData: Partial<Lead>) => {
    const newLead: Lead = {
      id: `lead-${Date.now()}`,
      buyerName: leadData.buyerName || 'Anonymous',
      buyerPhone: leadData.buyerPhone || '077 000 0000',
      buyerEmail: leadData.buyerEmail || 'visitor@gmail.com',
      message: leadData.message || 'Interested in this property.',
      propertyId: leadData.propertyId || 'prop-1',
      propertyTitle: leadData.propertyTitle || 'Listing',
      status: 'New',
      whatsappClicked: false,
      callClicked: false,
      date: new Date().toISOString().substring(0, 16).replace('T', ' '),
      notes: ''
    };
    setLeads(previous => [newLead, ...previous]);
  };

  const handleUpdateLeadStatus = (leadId: string, status: LeadStatus) => {
    setLeads(previous => previous.map(lead => (lead.id === leadId ? { ...lead, status } : lead)));
  };

  const handleSaveLeadNotes = (leadId: string, notes: string) => {
    setLeads(previous => previous.map(lead => (lead.id === leadId ? { ...lead, notes } : lead)));
  };

  const handleAddPayment = (newPayment: PlatformPayment) => {
    setPayments(previous => [newPayment, ...previous]);
  };

  const selectedProperty = listings.find(listing => listing.id === selectedPropertyId) || listings[0];

  if (isBooting) {
    return <WalkEstateLoader />;
  }

  const navigation = [
    { label: 'Discover', route: 'home' as const },
    { label: 'Find a home', route: 'search' as const },
    { label: 'AI tours', route: 'pricing' as const, isNew: true },
    { label: 'Sell direct', route: 'owner_dashboard' as const }
  ];

  return (
    <div className="walkestate-shell flex min-h-screen flex-col overflow-x-hidden antialiased">
      {activeRoute !== 'tour' && (
        <>
          <div className="we-utility">
            <div className="we-utility-copy">
              <span className="we-live-dot" aria-hidden="true" />
              <span><strong>Sri Lanka&apos;s direct-owner property network</strong> · No broker commissions</span>
            </div>
            <div className="we-utility-actions">
              <button className="we-utility-link" onClick={() => navigate('owner_dashboard')}>
                <Building2 size={13} /> Owner workspace
              </button>
              <a className="we-utility-link" href={adminPanelUrl}>
                <Lock size={12} /> Management
              </a>
              <div className="we-language-wrap" aria-label="Choose language">
                <LanguageSwitcher currentLang={currentLang} onChangeLang={setCurrentLang} />
              </div>
            </div>
          </div>

          <header className="we-header">
            <div className="we-header-inner">
              <button className="we-logo-button" onClick={() => navigate('home')} aria-label="WalkEstate home">
                <WalkEstateLogo />
              </button>

              <nav className="we-desktop-nav" aria-label="Main navigation">
                {navigation.map(item => {
                  const isActive = item.route === activeRoute || (item.route === 'search' && activeRoute === 'details');
                  return (
                    <button
                      key={item.route}
                      className={`we-nav-button ${isActive ? 'is-active' : ''}`}
                      onClick={() => navigate(item.route)}
                      aria-current={isActive ? 'page' : undefined}
                    >
                      {item.label}
                      {item.isNew && <span className="we-new-badge">NEW</span>}
                    </button>
                  );
                })}
              </nav>

              <div className="we-header-actions">
                <span className="we-trust-chip"><ShieldCheck /> Identity & deed checks</span>
                <button className="we-primary-button we-header-cta" onClick={() => navigate('owner_dashboard')}>
                  List your property <ArrowRight size={14} />
                </button>
                <button
                  className="we-menu-button"
                  onClick={() => setMobileMenuOpen(previous => !previous)}
                  aria-label={mobileMenuOpen ? 'Close navigation menu' : 'Open navigation menu'}
                  aria-expanded={mobileMenuOpen}
                  aria-controls="mobile-navigation"
                >
                  {mobileMenuOpen ? <X size={19} /> : <Menu size={19} />}
                </button>
              </div>
            </div>
          </header>

          {mobileMenuOpen && (
            <nav id="mobile-navigation" className="we-mobile-nav" aria-label="Mobile navigation">
              {navigation.map(item => {
                const isActive = item.route === activeRoute || (item.route === 'search' && activeRoute === 'details');
                return (
                  <button key={item.route} className={isActive ? 'is-active' : ''} onClick={() => navigate(item.route)}>
                    <span>{item.label}</span><ArrowRight size={14} />
                  </button>
                );
              })}
              <a href={adminPanelUrl}><span>Management console</span><Lock size={14} /></a>
            </nav>
          )}
        </>
      )}

      <main className={activeRoute === 'tour' ? 'fixed inset-0 z-[100]' : activeRoute === 'home' ? 'flex-1' : 'we-page-wrap flex-1'}>
        <div key={activeRoute} className={activeRoute === 'tour' ? 'h-full' : 'we-page-enter'}>
          {activeRoute === 'home' && (
            <LandingPage
              currentLang={currentLang}
              featuredListings={listings.filter(listing => listing.status === 'Live')}
              onNavigateToSearch={() => navigate('search')}
              onNavigateToDetails={openProperty}
              onNavigateToListProperty={() => navigate('owner_dashboard')}
              onNavigateToPricing={() => navigate('pricing')}
              onNavigateToTour={openTour}
            />
          )}

          {activeRoute === 'search' && (
            <SearchPage
              currentLang={currentLang}
              listings={listings.filter(listing => listing.status === 'Live')}
              onNavigateToDetails={openProperty}
              onNavigateToTour={openTour}
            />
          )}

          {activeRoute === 'details' && (
            <DetailsPage
              currentLang={currentLang}
              property={selectedProperty}
              allProperties={listings.filter(listing => listing.status === 'Live')}
              onNavigateBack={() => navigate('search')}
              onNavigateToTour={openTour}
              onNavigateToDetails={openProperty}
              onSubmitContactForm={handleAddLead}
            />
          )}

          {activeRoute === 'tour' && (
            <TourViewerPage
              currentLang={currentLang}
              property={selectedProperty}
              onExitTour={() => navigate('details')}
            />
          )}

          {activeRoute === 'pricing' && (
            <PricingPage currentLang={currentLang} onNavigateToCreateListing={() => navigate('owner_dashboard')} />
          )}

          {activeRoute === 'owner_dashboard' && (
            <OwnerDashboard
              ownerId="owner-101"
              listings={listings}
              tourJobs={tourJobs}
              leads={leads}
              payments={payments}
              onAddListing={handleAddListing}
              onUpdateListingStatus={handleUpdateListingStatus}
              onAddTourJob={handleAddTourJob}
              onUpdateTourJob={handleUpdateTourJob}
              onUpdateLeadStatus={handleUpdateLeadStatus}
              onSaveLeadNotes={handleSaveLeadNotes}
              onAddPayment={handleAddPayment}
              currentLang={currentLang}
            />
          )}
        </div>
      </main>

      {activeRoute !== 'tour' && (
        <footer className="we-footer">
          <div className="we-footer-main">
            <div className="we-footer-brand">
              <WalkEstateLogo inverse />
              <p>
                A calmer, clearer way to discover Sri Lankan property. Explore immersive homes, understand every trust signal, and speak directly with verified owners.
              </p>
              <div className="we-footer-trust">
                <span>Direct owner contact</span><span>AI walkable tours</span><span>Transparent flat fees</span>
              </div>
            </div>
            <div>
              <h3>Explore WalkEstate</h3>
              <ul>
                <li><button onClick={() => navigate('search')}>Homes for sale</button></li>
                <li><button onClick={() => navigate('search')}>Rentals & land</button></li>
                <li><button onClick={() => navigate('pricing')}>AI tour packages</button></li>
                <li><button onClick={() => navigate('owner_dashboard')}>List a property</button></li>
              </ul>
            </div>
            <div>
              <h3>Built for confidence</h3>
              <ul>
                <li><button onClick={() => navigate('home')}>How it works</button></li>
                <li><button onClick={() => navigate('home')}>Verification standards</button></li>
                <li><button onClick={() => navigate('pricing')}>Simple pricing</button></li>
                <li><a className="inline-flex items-center gap-1 text-white/60 hover:text-white" href="mailto:hello@walkestate.lk"><Globe2 size={13} /> hello@walkestate.lk</a></li>
              </ul>
            </div>
          </div>
          <div className="we-footer-bottom">
            <span>© {new Date().getFullYear()} WalkEstate. Property, made walkable.</span>
            <span className="inline-flex items-center gap-1"><Sparkles size={12} /> Designed in Sri Lanka for buyers everywhere.</span>
          </div>
        </footer>
      )}
    </div>
  );
}
