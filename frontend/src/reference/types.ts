/**
 * @license
 * SPDX-License-Identifier: Apache-2.0
 */

export type PropertyType = 'House' | 'Apartment' | 'Land' | 'Commercial';
export type ListingStatus = 'Pending' | 'Approved' | 'Rejected' | 'Live';
export type WalkTourStatus = 'processing' | 'ready' | 'quality_failed';
export type LeadStatus = 'New' | 'Contacted' | 'Visit Scheduled' | 'Closed' | 'Spam';
export type TourJobStatus = 'Video Uploaded' | 'Quality Checking' | 'Payment Required' | 'Payment Successful' | 'Queued for Reconstruction' | 'Creating 3D Model' | 'Generating Walking Points' | 'Creating Room Labels' | 'Ready for Preview' | 'Published' | 'Failed';
export type PaymentPurpose = 'AI Tour Generation' | 'Verified Listing Badge' | 'Featured Listing Upgrade' | 'Owner Premium Subscription';
export type PaymentStatus = 'Pending' | 'Completed' | 'Refunded';

export interface LocationInfo {
  province: string;
  district: string;
  city: string;
  area: string;
  exactAddress: string;
  isPublicAddress: boolean;
}

export interface VerificationDocs {
  nicUploaded: boolean;
  deedUploaded: boolean;
  surveyPlanUploaded: boolean;
  utilityBillUploaded: boolean;
}

export interface PropertyListing {
  id: string;
  title: string;
  description: string;
  priceLKR: number;
  type: PropertyType;
  saleOrRent: 'Sale' | 'Rent';
  location: LocationInfo;
  bedrooms?: number;
  bathrooms?: number;
  floorAreaSqFt?: number;
  landSizePerches?: number;
  parkingSpaces?: number;
  floorsCount?: number;
  furnishedStatus: 'Furnished' | 'Unfurnished' | 'Semi-Furnished';
  features: string[];
  images: string[];
  videoUrl?: string;
  walkTourEnabled: boolean;
  walkTourStatus?: WalkTourStatus;
  walkTourQualityScore?: number;
  walkTourVerifiedAreas?: number;
  walkTourExpectedAreas?: number;
  walkTourQualityNote?: string;
  walkTourUrl?: string;
  walkTourModelUrl?: string;
  walkTourCollisionUrl?: string;
  walkTourSettingsUrl?: string;
  walkTourPosterUrl?: string;
  walkTourManifestUrl?: string;
  verifiedOwner: boolean;
  trustScore: number;
  documents: VerificationDocs;
  status: ListingStatus;
  ownerId: string;
  ownerName: string;
  ownerPhone: string;
  ownerEmail: string;
  lawyerReviewed?: boolean;
}

export interface TourJob {
  id: string;
  propertyId: string;
  propertyTitle: string;
  ownerId: string;
  ownerName: string;
  status: TourJobStatus;
  progressPercentage: number;
  videoQualityScore?: number; // 0-100
  provider: 'WalkEstate AI Eng v1.2' | 'Gaussian Reconstruction Engine' | 'IndoorPhotogrammetry v2';
  paymentStatus: 'Unpaid' | 'Paid' | 'Refunded';
  errorMessage?: string;
  createdAt: string;
}

export interface Lead {
  id: string;
  buyerName: string;
  buyerPhone: string;
  buyerEmail: string;
  message: string;
  propertyId: string;
  propertyTitle: string;
  status: LeadStatus;
  whatsappClicked: boolean;
  callClicked: boolean;
  date: string;
  notes?: string;
}

export interface PlatformPayment {
  id: string;
  listingId: string;
  listingTitle: string;
  ownerId: string;
  ownerName: string;
  purpose: PaymentPurpose;
  amountLKR: number;
  provider: 'PayHere' | 'WEBXPAY' | 'Mock Sandbox';
  status: PaymentStatus;
  date: string;
}

export type AppLanguage = 'en' | 'si' | 'ta';

export interface TranslationSet {
  searchPlaceholders: string;
  save: string;
  whatsapp: string;
  ownerVerified: string;
  aiTour: string;
  listProperty: string;
  viewProperty: string;
}
