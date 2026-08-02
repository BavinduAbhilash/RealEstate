import React from 'react';
import { Check, ShieldCheck, Sparkles, AlertCircle, Phone, ArrowRight } from 'lucide-react';
import { AppLanguage } from '../types';
import { formatLKR } from './SharedComponents';

interface PricingPageProps {
  currentLang: AppLanguage;
  onNavigateToCreateListing: () => void;
}

export const PricingPage: React.FC<PricingPageProps> = ({ currentLang, onNavigateToCreateListing }) => {
  const packages = [
    {
      name: 'Free Listing',
      priceLKR: 0,
      period: 'Forever',
      popular: false,
      tagline: 'Basic self-managed advertisement',
      features: [
        'Standard text & photo uploads',
        'Direct buyer connection',
        'Visible for 3 months',
        'Basic local search filter indexing'
      ],
      cta: 'Post Free Listing'
    },
    {
      name: 'Owner Verified',
      priceLKR: 4900,
      period: 'One-off fee',
      popular: false,
      tagline: 'Stand out with full title validation',
      features: [
        'Checked Badge placed on directory',
        'Deed draft verified manually by team',
        'Up to 12 months search active visibility',
        'Featured near typical suburb queries',
        'Direct leads workspace integration'
      ],
      cta: 'Upgrade to Checked Owner'
    },
    {
      name: 'AI Walkable Tour Combo',
      priceLKR: 14500,
      period: 'One-off compilation',
      popular: true,
      tagline: 'Our best seller bundle for modern houses',
      features: [
        'Everything in Verified Owner package',
        '3D Walkable Tour compiled from smartphone video',
        'Step-by-step Street View arrow overlays',
        'Blinking radar floor layout integration',
        'Highlight pins for premium design items',
        'Continuous active site presence for 24 months'
      ],
      cta: 'Post with AI Tour'
    },
    {
      name: 'Developer & Corporate Pack',
      priceLKR: 45000,
      period: 'Per 5 active listings',
      popular: false,
      tagline: 'Designed for boutique developers and builders',
      features: [
        'Up to 5 live high-fidelity listings',
        '5 custom-compiled AI Walkable Tour packages',
        'Bulk lawyer-certified title check queues',
        'Direct leads routed to CRM email databases',
        'Priority reconstruction server rendering speeds'
      ],
      cta: 'Contact Sales Partner'
    }
  ];

  return (
    <div className="walk-pricing space-y-12 pb-16">
      {/* Header section */}
      <div className="text-center max-w-3xl mx-auto space-y-4">
        <span className="text-xs text-teal-650 bg-teal-50 border border-teal-100 px-3 py-1 rounded-full font-bold uppercase tracking-wider">
          Fixed Cost, High Leverage
        </span>
        <h1 className="text-2xl sm:text-4xl font-display font-medium text-gray-950">
          Commission-Free Real Estate Marketing for Sri Lanka
        </h1>
        <p className="text-xs sm:text-sm text-gray-550 leading-relaxed font-sans">
          Bypass middlemen who demand hundreds of thousands of LKR in commissions. Pay once for high-fidelity interactive media compilation, and list your home directly.
        </p>
      </div>

      {/* Comparison Grid */}
      <div className="bg-amber-50/70 border border-amber-250 rounded-3xl p-6 sm:p-8 grid grid-cols-1 md:grid-cols-2 gap-8 max-w-4xl mx-auto items-center">
        <div className="space-y-3.5">
          <span className="text-[10px] bg-amber-100 text-amber-900 px-2.5 py-0.5 rounded font-bold uppercase tracking-wider">Traditional brokers (3%)</span>
          <h3 className="text-lg font-bold text-gray-900 leading-tight">Paying Rs. 15 Lakhs+ on a typical Rs. 5 Crores Sale is excessive.</h3>
          <p className="text-xs text-gray-650 leading-relaxed font-sans">
            Most agents in Colombo charge high commission percentages and take weeks to bring active prospects. Often, listings are duplicated across other sites or shared with sub-agents, clouding ownership details.
          </p>
        </div>

        <div className="bg-white border border-amber-200/50 p-6 rounded-2xl space-y-3 shadow-xs">
          <span className="text-[10px] bg-teal-100 text-teal-900 px-2.5 py-0.5 rounded font-bold uppercase tracking-wider">WalkEstate platform Guarantee</span>
          <h3 className="text-base font-bold text-teal-750">One flat fee. Genuine verified sellers. Live leads.</h3>
          <p className="text-xs text-gray-500 leading-relaxed font-sans">
            We render 3D walking plans from standard smartphone footage, verify deed ownership status, and connect interested buyers directly to your WhatsApp with single click triggers.
          </p>
        </div>
      </div>

      {/* Plans list */}
      <div className="grid grid-cols-1 md:grid-cols-4 gap-6">
        {packages.map((pkg, idx) => (
          <div
            key={idx}
            className={`bg-white border rounded-3xl p-5 flex flex-col justify-between transition-all ${
              pkg.popular 
                ? 'border-teal-500 ring-2 ring-teal-500/20 shadow-md relative scale-102' 
                : 'border-gray-150 shadow-2xs hover:border-gray-250'
            }`}
          >
            {pkg.popular && (
              <span className="absolute -top-3 left-1/2 -translate-x-1/2 bg-teal-600 text-white text-[10px] font-bold px-3 py-0.5 rounded-full uppercase tracking-widest">
                Owner Favorite
              </span>
            )}

            <div className="space-y-4">
              <div className="space-y-1">
                <h4 className="text-sm font-bold text-gray-950 uppercase tracking-wide">{pkg.name}</h4>
                <p className="text-[10px] text-gray-500 leading-snug">{pkg.tagline}</p>
              </div>

              <div className="flex items-baseline gap-0.5 font-mono">
                <span className="text-2xl font-bold text-gray-950">
                  {pkg.priceLKR === 0 ? 'Free' : formatLKR(pkg.priceLKR)}
                </span>
                {pkg.period && <span className="text-[9px] text-gray-400 font-sans font-normal"> / {pkg.period}</span>}
              </div>

              <ul className="space-y-2 border-t border-gray-100 pt-4 text-[10px] text-gray-650">
                {pkg.features.map((feat, fIdx) => (
                  <li key={fIdx} className="flex items-start gap-2 leading-relaxed">
                    <Check className="h-3. w-3.5 text-teal-600 shrink-0 mt-0.5" />
                    <span>{feat}</span>
                  </li>
                ))}
              </ul>
            </div>

            <button
              onClick={onNavigateToCreateListing}
              className={`w-full text-center text-xs py-2 rounded-xl font-bold transition-all cursor-pointer mt-6 ${
                pkg.popular
                  ? 'bg-teal-600 hover:bg-teal-700 text-white shadow-xs'
                  : 'bg-gray-100 hover:bg-gray-200 text-gray-800'
              }`}
            >
              {pkg.cta}
            </button>
          </div>
        ))}
      </div>
    </div>
  );
};
