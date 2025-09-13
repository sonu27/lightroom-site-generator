#!/usr/bin/env node

import { createClient } from '@supabase/supabase-js';
import { Storage } from '@google-cloud/storage';
import * as fs from 'fs/promises';
import * as path from 'path';
import * as dotenv from 'dotenv';
import * as https from 'https';
import * as http from 'http';

// Load environment variables
dotenv.config();

interface Location {
    longitude?: number;
    latitude?: number;
    city?: string;
    country?: string;
    state?: string;
    sublocation?: string[];
}

interface Photo {
    ID: string;
    Title: string;
    CaptureDate: string;
    Location?: Location;
    ImageURL: string;
    Camera: string;
    Lens: string;
    ISO: number;
    Aperture: string;
    ShutterSpeed: string;
    FocalLength: string;
    Copyright: string;
    Width: number;
    Height: number;
    DownloadImageURL: string;
}

interface Album {
    ID: string;
    Name: string;
    URL: string;
    CoverImageURL: string;
    DownloadCoverImageURL: string;
    CoverWidth: number;
    CoverHeight: number;
    Photos: Photo[];
}

interface SiteData {
    Title: string;
    Albums: Album[];
    Photos: Photo[];
}

interface Database {
    public: {
        Tables: {
            albums: {
                Row: {
                    id: number;
                    created_at: string;
                    name: string;
                    description: string | null;
                    slug: string;
                };
                Insert: {
                    id?: number;
                    created_at?: string;
                    name: string;
                    description?: string | null;
                    slug: string;
                };
                Update: {
                    id?: number;
                    created_at?: string;
                    name?: string;
                    description?: string | null;
                    slug?: string;
                };
            };
            photos: {
                Row: {
                    id: number;
                    created_at: string;
                    album_id: number | null;
                    name: string | null;
                    exif: Record<string, any>;
                    slug: string;
                    lr_id: string;
                    image_url: string | null;
                    width: number | null;
                    height: number | null;
                };
                Insert: {
                    id?: number;
                    created_at?: string;
                    album_id?: number | null;
                    name?: string | null;
                    exif?: Record<string, any>;
                    slug: string;
                    lr_id: string;
                    image_url?: string | null;
                    width?: number | null;
                    height?: number | null;
                };
                Update: {
                    id?: number;
                    created_at?: string;
                    album_id?: number | null;
                    name?: string | null;
                    exif?: Record<string, any>;
                    slug?: string;
                    lr_id?: string;
                    image_url?: string | null;
                    width?: number | null;
                    height?: number | null;
                };
            };
        };
    };
}

class GcpStorageSync {
    private storage: Storage;
    private bucketName: string;

    constructor() {
        const projectId = process.env.GCP_PROJECT_ID;
        const bucketName = process.env.GCP_BUCKET_NAME;

        if (!projectId || !bucketName) {
            throw new Error('Missing GCP_PROJECT_ID or GCP_BUCKET_NAME environment variables');
        }

        this.bucketName = bucketName;
        
        // Initialize Google Cloud Storage
        // Uses GOOGLE_APPLICATION_CREDENTIALS if set, otherwise default credentials
        this.storage = new Storage({
            projectId: projectId
        });
    }

    /**
     * Read local image file or download from URL and return as Buffer
     */
    private async downloadImage(url: string, photo: Photo): Promise<Buffer> {
        // Check if this is a local relative path
        if (!url.startsWith('http')) {
            // Try to find the image in the static directory using ImageURL path
            const staticImagePath = path.join(process.cwd(), 'static', photo.ImageURL);
            
            try {
                const imageBuffer = await fs.readFile(staticImagePath);
                return imageBuffer;
            } catch (error) {
                throw new Error(`Failed to read local image file: ${staticImagePath} - ${error}`);
            }
        }

        // Download from URL if it's a full URL
        return new Promise((resolve, reject) => {
            const client = url.startsWith('https:') ? https : http;
            
            client.get(url, (response) => {
                if (response.statusCode !== 200) {
                    reject(new Error(`Failed to download image: ${response.statusCode}`));
                    return;
                }

                const chunks: Buffer[] = [];
                response.on('data', (chunk) => chunks.push(chunk));
                response.on('end', () => resolve(Buffer.concat(chunks)));
                response.on('error', reject);
            }).on('error', reject);
        });
    }

    /**
     * Upload image to GCP bucket with flat structure
     */
    async uploadImage(photo: Photo, albumSlug: string): Promise<string | null> {
        try {
            if (!photo.DownloadImageURL) {
                console.warn(`⚠️  No download URL for photo ${photo.ID}`);
                return null;
            }

            // Generate filename using existing slug logic (flat structure)
            const photoSlug = this.generatePhotoSlug(photo.Title, photo.ID);
            const filename = `${photoSlug}.jpg`;

            // Check if file already exists
            const bucket = this.storage.bucket(this.bucketName);
            const file = bucket.file(filename);
            const [exists] = await file.exists();

            if (exists) {
                // Return existing public URL
                return `https://storage.googleapis.com/${this.bucketName}/${filename}`;
            }

            console.log(`    📤 Uploading ${filename}...`);

            // Read local image file (using ImageURL instead of DownloadImageURL)
            const imageBuffer = await this.downloadImage(photo.DownloadImageURL, photo);

            // Upload to GCP bucket
            await file.save(imageBuffer, {
                metadata: {
                    contentType: 'image/jpeg',
                    metadata: {
                        'lr-id': photo.ID,
                        'album-slug': albumSlug,
                        'photo-title': photo.Title || '',
                        'upload-date': new Date().toISOString()
                    }
                }
                // Removed public: true due to uniform bucket-level access
            });

            // Return public URL
            const publicUrl = `https://storage.googleapis.com/${this.bucketName}/${filename}`;
            console.log(`    ✅ Uploaded: ${filename}`);
            
            return publicUrl;

        } catch (error) {
            console.error(`❌ Error uploading photo ${photo.ID}:`, error);
            return null;
        }
    }

    /**
     * Generate a URL-friendly slug from a string (copied from SupabaseSync)
     */
    private generateSlug(text: string): string {
        return text
            .toLowerCase()
            .trim()
            .replace(/[^\w\s-]/g, '') // Remove special characters
            .replace(/[\s_-]+/g, '-') // Replace spaces and underscores with hyphens
            .replace(/^-+|-+$/g, ''); // Remove leading/trailing hyphens
    }

    /**
     * Generate a unique slug for a photo (copied from SupabaseSync)
     */
    private generatePhotoSlug(title: string, lrId: string): string {
        if (!title || title.trim() === '') {
            return lrId;
        }
        // Use last X characters of LR ID to keep slug readable but unique
        return `${this.generateSlug(title)}-${lrId.slice(-3)}`;
    }

    /**
     * Upload all images from albums to GCP bucket
     */
    async uploadImages(albums: Album[]): Promise<Map<string, string>> {
        console.log('☁️  Starting GCP bucket upload...');
        
        const gcpUrlMap = new Map<string, string>(); // photo ID -> GCP URL
        let totalPhotos = 0;
        let uploadedPhotos = 0;

        // Count total photos
        for (const album of albums) {
            totalPhotos += album.Photos.length;
        }

        for (const album of albums) {
            const albumSlug = this.generateSlug(album.Name);
            console.log(`  📁 Processing ${album.Photos.length} photos for album: ${album.Name}`);

            for (const photo of album.Photos) {
                const gcpUrl = await this.uploadImage(photo, albumSlug);
                if (gcpUrl) {
                    gcpUrlMap.set(photo.ID, gcpUrl);
                    uploadedPhotos++;
                }
            }
        }

        console.log(`☁️  GCP upload completed: ${uploadedPhotos}/${totalPhotos} photos uploaded`);
        return gcpUrlMap;
    }
}

class SupabaseSync {
    private supabase;

    constructor() {
        const supabaseUrl = process.env.SUPABASE_URL;
        const supabaseServiceKey = process.env.SUPABASE_SERVICE_ROLE_KEY;

        if (!supabaseUrl || !supabaseServiceKey) {
            throw new Error('Missing SUPABASE_URL or SUPABASE_SERVICE_ROLE_KEY environment variables');
        }

        this.supabase = createClient<Database>(supabaseUrl, supabaseServiceKey);
    }

    /**
     * Generate a URL-friendly slug from a string
     */
    private generateSlug(text: string): string {
        return text
            .toLowerCase()
            .trim()
            .replace(/[^\w\s-]/g, '') // Remove special characters
            .replace(/[\s_-]+/g, '-') // Replace spaces and underscores with hyphens
            .replace(/^-+|-+$/g, ''); // Remove leading/trailing hyphens
    }

    /**
     * Generate a unique slug for a photo by combining title and LR ID
     */
    private generatePhotoSlug(title: string, lrId: string): string {
        if (!title || title.trim() === '') {
            return lrId;
        }
        // Use last X characters of LR ID to keep slug readable but unique
        return `${this.generateSlug(title)}-${lrId.slice(-3)}`;
    }

    /**
     * Parse capture date string and return ISO timestamp for PostgreSQL
     */
    private parseCaptureTimestamp(captureDate: string): string | null {
        if (!captureDate || captureDate.trim() === '') {
            return null;
        }

        // Try parsing different date formats
        const formats = [
            // Format from Go FormatCaptureDate: "January 2, 2006 15:04"
            /^(\w+) (\d{1,2}), (\d{4}) (\d{1,2}):(\d{2})$/,
            // ISO 8601 formats
            /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}/,
            // Other common formats
            /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}/,
            /^\d{4}:\d{2}:\d{2} \d{2}:\d{2}:\d{2}/,
        ];

        // Try direct parsing first (handles ISO formats)
        let date = new Date(captureDate);
        if (!isNaN(date.getTime())) {
            return date.toISOString();
        }

        // Handle "January 2, 2006 15:04" format specifically
        const monthNames = [
            'january', 'february', 'march', 'april', 'may', 'june',
            'july', 'august', 'september', 'october', 'november', 'december'
        ];

        const match = captureDate.match(/^(\w+) (\d{1,2}), (\d{4}) (\d{1,2}):(\d{2})$/i);
        if (match) {
            const [, monthName, day, year, hour, minute] = match;
            if (monthName && day && year && hour && minute) {
                const month = monthNames.indexOf(monthName.toLowerCase());

                if (month !== -1) {
                    date = new Date(
                        parseInt(year),
                        month,
                        parseInt(day),
                        parseInt(hour),
                        parseInt(minute)
                    );

                    if (!isNaN(date.getTime())) {
                        return date.toISOString();
                    }
                }
            }
        }

        // Try replacing colons with dashes for EXIF date format "2024:01:15 14:30:45"
        if (captureDate.includes(':') && captureDate.length >= 19) {
            const exifFormat = captureDate.replace(/^(\d{4}):(\d{2}):(\d{2})/, '$1-$2-$3');
            date = new Date(exifFormat);
            if (!isNaN(date.getTime())) {
                return date.toISOString();
            }
        }

        console.warn(`⚠️  Could not parse capture date: "${captureDate}"`);
        return null;
    }

    /**
     * Generate image URL for a photo
     */
    private generateImageUrl(photo: Photo): string {
        const photoSlug = this.generatePhotoSlug(photo.Title, photo.ID);
        const filename = `${photoSlug}.jpg`;
        return `https://img.amarjeet.photos/${filename}`;
    }

    /**
     * Build EXIF data object from photo with optional GCP URL
     */
    private buildExifData(photo: Photo, gcpUrl?: string): Record<string, any> {
        const exif: Record<string, any> = {};

        // Camera information
        if (photo.Camera) exif.camera = photo.Camera;
        if (photo.Lens) exif.lens = photo.Lens;

        // Technical settings
        if (photo.ISO) exif.iso = photo.ISO;
        if (photo.Aperture) exif.aperture = photo.Aperture;
        if (photo.ShutterSpeed) exif.shutterSpeed = photo.ShutterSpeed;
        if (photo.FocalLength) exif.focalLength = photo.FocalLength;

        // Date and location
        if (photo.CaptureDate) exif.captureDate = photo.CaptureDate;
        if (photo.Location) exif.location = photo.Location;

        // Download URL only (imageUrl moved to dedicated column)
        if (photo.DownloadImageURL) exif.downloadImageUrl = photo.DownloadImageURL;

        // Copyright
        if (photo.Copyright) exif.copyright = photo.Copyright;

        return exif;
    }

    /**
     * Sync albums to Supabase
     */
    private async syncAlbums(albums: Album[]): Promise<Map<string, number>> {
        console.log(`📁 Syncing ${albums.length} albums...`);

        const albumIdMap = new Map<string, number>();

        for (const album of albums) {
            const slug = this.generateSlug(album.Name);

            // Check if album already exists
            const { data: existingAlbum, error: selectError } = await this.supabase
                .from('albums')
                .select('id, name, slug')
                .eq('slug', slug)
                .single();

            if (selectError && selectError.code !== 'PGRST116') {
                console.error(`❌ Error checking existing album ${album.Name}:`, selectError);
                continue;
            }

            let albumId: number;

            if (existingAlbum) {
                // Update existing album
                const { data: updatedAlbum, error: updateError } = await this.supabase
                    .from('albums')
                    .update({
                        name: album.Name,
                        description: `Album containing ${album.Photos.length} photos`
                    })
                    .eq('id', existingAlbum.id)
                    .select('id')
                    .single();

                if (updateError) {
                    console.error(`❌ Error updating album ${album.Name}:`, updateError);
                    continue;
                }

                albumId = updatedAlbum!.id;
                console.log(`✅ Updated album: ${album.Name} (ID: ${albumId})`);
            } else {
                // Insert new album
                const { data: newAlbum, error: insertError } = await this.supabase
                    .from('albums')
                    .insert({
                        name: album.Name,
                        description: `Album containing ${album.Photos.length} photos`,
                        slug: slug
                    })
                    .select('id')
                    .single();

                if (insertError) {
                    console.error(`❌ Error inserting album ${album.Name}:`, insertError);
                    continue;
                }

                albumId = newAlbum!.id;
                console.log(`✅ Created album: ${album.Name} (ID: ${albumId})`);
            }

            albumIdMap.set(album.ID, albumId);
        }

        return albumIdMap;
    }

    /**
     * Sync photos to Supabase with optional GCP URLs
     */
    private async syncPhotos(albums: Album[], albumIdMap: Map<string, number>, gcpUrlMap?: Map<string, string>): Promise<void> {
        console.log('📸 Syncing photos...');

        let totalPhotos = 0;
        let processedPhotos = 0;

        for (const album of albums) {
            totalPhotos += album.Photos.length;
        }

        for (const album of albums) {
            const albumId = albumIdMap.get(album.ID);
            if (!albumId) {
                console.warn(`⚠️  No album ID found for album ${album.Name}, skipping photos`);
                continue;
            }

            console.log(`  📷 Processing ${album.Photos.length} photos for album: ${album.Name}`);

            for (const photo of album.Photos) {
                const slug = this.generatePhotoSlug(photo.Title, photo.ID);
                const gcpUrl = gcpUrlMap?.get(photo.ID);
                const exifData = this.buildExifData(photo, gcpUrl);
                const captureTimestamp = this.parseCaptureTimestamp(photo.CaptureDate);
                const imageUrl = this.generateImageUrl(photo);

                // Check if photo already exists
                const { data: existingPhoto, error: selectError } = await this.supabase
                    .from('photos')
                    .select('id, name, slug, lr_id')
                    .eq('lr_id', photo.ID)
                    .single();

                if (selectError && selectError.code !== 'PGRST116') {
                    console.error(`❌ Error checking existing photo ${photo.ID}:`, selectError);
                    continue;
                }

                if (existingPhoto) {
                    // Update existing photo
                    const { error: updateError } = await this.supabase
                        .from('photos')
                        .update({
                            album_id: albumId,
                            name: photo.Title || null,
                            exif: exifData,
                            slug: slug,
                            capture_timestamp: captureTimestamp,
                            image_url: imageUrl,
                            width: photo.Width || null,
                            height: photo.Height || null
                        })
                        .eq('id', existingPhoto.id);

                    if (updateError) {
                        console.error(`❌ Error updating photo ${photo.ID}:`, updateError);
                        continue;
                    }

                    console.log(`    ✅ Updated photo: ${photo.Title || photo.ID} (slug: ${slug})`);
                } else {
                    // Insert new photo
                    const { error: insertError } = await this.supabase
                        .from('photos')
                        .insert({
                            album_id: albumId,
                            name: photo.Title || null,
                            exif: exifData,
                            slug: slug,
                            lr_id: photo.ID,
                            capture_timestamp: captureTimestamp,
                            image_url: imageUrl,
                            width: photo.Width || null,
                            height: photo.Height || null
                        });

                    if (insertError) {
                        console.error(`❌ Error inserting photo ${photo.ID}:`, insertError);
                        continue;
                    }

                    console.log(`    ✅ Created photo: ${photo.Title || photo.ID} (slug: ${slug})`);
                }

                processedPhotos++;
            }
        }

        console.log(`📸 Processed ${processedPhotos}/${totalPhotos} photos`);
    }

    /**
     * Clean up orphaned records
     */
    private async cleanupOrphanedRecords(siteData: SiteData): Promise<void> {
        console.log('🧹 Cleaning up orphaned records...');

        // Get all Lightroom IDs from site data
        const activeLrIds = new Set<string>();
        const activeAlbumSlugs = new Set<string>();

        siteData.Albums.forEach(album => {
            activeAlbumSlugs.add(this.generateSlug(album.Name));
            album.Photos.forEach(photo => {
                activeLrIds.add(photo.ID);
            });
        });

        // Remove photos that are no longer in Lightroom
        const { data: allPhotos, error: photosError } = await this.supabase
            .from('photos')
            .select('id, lr_id, name');

        if (photosError) {
            console.error('❌ Error fetching photos for cleanup:', photosError);
            return;
        }

        const photosToDelete = allPhotos?.filter(photo => !activeLrIds.has(photo.lr_id)) || [];

        if (photosToDelete.length > 0) {
            const { error: deletePhotosError } = await this.supabase
                .from('photos')
                .delete()
                .in('id', photosToDelete.map(p => p.id));

            if (deletePhotosError) {
                console.error('❌ Error deleting orphaned photos:', deletePhotosError);
            } else {
                console.log(`🗑️  Deleted ${photosToDelete.length} orphaned photos`);
            }
        }

        // Remove albums that are no longer active
        const { data: allAlbums, error: albumsError } = await this.supabase
            .from('albums')
            .select('id, slug, name');

        if (albumsError) {
            console.error('❌ Error fetching albums for cleanup:', albumsError);
            return;
        }

        const albumsToDelete = allAlbums?.filter(album => !activeAlbumSlugs.has(album.slug)) || [];

        if (albumsToDelete.length > 0) {
            const { error: deleteAlbumsError } = await this.supabase
                .from('albums')
                .delete()
                .in('id', albumsToDelete.map(a => a.id));

            if (deleteAlbumsError) {
                console.error('❌ Error deleting orphaned albums:', deleteAlbumsError);
            } else {
                console.log(`🗑️  Deleted ${albumsToDelete.length} orphaned albums`);
            }
        }
    }

    /**
     * Main sync function with optional GCP upload
     */
    async sync(gcpUrlMap?: Map<string, string>): Promise<void> {
        try {
            console.log('🚀 Starting Supabase sync...');

            // Read site-data.json
            const siteDataPath = path.join(process.cwd(), 'site-data.json');
            const siteDataContent = await fs.readFile(siteDataPath, 'utf-8');
            const siteData: SiteData = JSON.parse(siteDataContent);

            console.log(`📊 Found ${siteData.Albums.length} albums and ${siteData.Photos.length} total photos`);

            // Sync albums first
            const albumIdMap = await this.syncAlbums(siteData.Albums);

            // Then sync photos (with optional GCP URLs)
            await this.syncPhotos(siteData.Albums, albumIdMap, gcpUrlMap);

            // Clean up orphaned records
            await this.cleanupOrphanedRecords(siteData);

            console.log('✅ Supabase sync completed successfully!');

        } catch (error) {
            console.error('❌ Sync failed:', error);
            process.exit(1);
        }
    }
}

// Main execution
async function main() {
    try {
        console.log('🚀 Starting lightroom-site sync...');
        
        // Read site-data.json
        const siteDataPath = path.join(process.cwd(), 'site-data.json');
        const siteDataContent = await fs.readFile(siteDataPath, 'utf-8');
        const siteData: SiteData = JSON.parse(siteDataContent);

        let gcpUrlMap: Map<string, string> | undefined;

        // Check if GCP upload should be skipped
        if (process.env.SKIP_GCP_UPLOAD === 'true') {
            console.log('⏭️  SKIP_GCP_UPLOAD is enabled, skipping bucket upload');
        } else if (process.env.GCP_PROJECT_ID && process.env.GCP_BUCKET_NAME) {
            console.log('🔑 GCP credentials found, enabling bucket upload...');
            
            // Upload images to GCP bucket
            const gcpSync = new GcpStorageSync();
            gcpUrlMap = await gcpSync.uploadImages(siteData.Albums);
        } else {
            console.log('⚠️  GCP credentials not found, skipping bucket upload');
            console.log('   Set GCP_PROJECT_ID and GCP_BUCKET_NAME to enable GCP upload');
            console.log('   Or set SKIP_GCP_UPLOAD=true to explicitly skip upload');
        }

        // Sync to Supabase (with optional GCP URLs)
        const supabaseSync = new SupabaseSync();
        await supabaseSync.sync(gcpUrlMap);

        console.log('🎉 Complete sync finished successfully!');
        
    } catch (error) {
        console.error('❌ Failed to initialize sync:', error);
        process.exit(1);
    }
}

// Run if this file is executed directly
if (require.main === module) {
    main();
}

export { SupabaseSync, GcpStorageSync };
