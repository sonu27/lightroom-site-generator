document.addEventListener('DOMContentLoaded', function() {
    initThemeToggle();
    initMobileMenu();
    initLightbox();
    initNavLinks();
});

// Theme Toggle functionality
function initThemeToggle() {
    const themeToggle = document.querySelector('.theme-toggle');
    if (!themeToggle) return;

    // Set initial theme based on user preference or default to light
    const prefersDarkScheme = window.matchMedia('(prefers-color-scheme: dark)');
    const currentTheme = localStorage.getItem('theme');

    if (currentTheme === 'dark' || (!currentTheme && prefersDarkScheme.matches)) {
        document.documentElement.setAttribute('data-theme', 'dark');
        themeToggle.innerHTML = `
            <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="12" cy="12" r="5"></circle>
                <line x1="12" y1="1" x2="12" y2="3"></line>
                <line x1="12" y1="21" x2="12" y2="23"></line>
                <line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line>
                <line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line>
                <line x1="1" y1="12" x2="3" y2="12"></line>
                <line x1="21" y1="12" x2="23" y2="12"></line>
                <line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line>
                <line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line>
            </svg>
            <span>Light Mode</span>
        `;
    } else {
        document.documentElement.setAttribute('data-theme', 'light');
        themeToggle.innerHTML = `
            <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path>
            </svg>
            <span>Dark Mode</span>
        `;
    }

    // Toggle theme on button click
    themeToggle.addEventListener('click', () => {
        let theme = document.documentElement.getAttribute('data-theme');
        let newTheme = theme === 'light' ? 'dark' : 'light';

        document.documentElement.setAttribute('data-theme', newTheme);
        localStorage.setItem('theme', newTheme);

        // Update button icon and text
        if (newTheme === 'dark') {
            themeToggle.innerHTML = `
                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <circle cx="12" cy="12" r="5"></circle>
                    <line x1="12" y1="1" x2="12" y2="3"></line>
                    <line x1="12" y1="21" x2="12" y2="23"></line>
                    <line x1="4.22" y1="4.22" x2="5.64" y2="5.64"></line>
                    <line x1="18.36" y1="18.36" x2="19.78" y2="19.78"></line>
                    <line x1="1" y1="12" x2="3" y2="12"></line>
                    <line x1="21" y1="12" x2="23" y2="12"></line>
                    <line x1="4.22" y1="19.78" x2="5.64" y2="18.36"></line>
                    <line x1="18.36" y1="5.64" x2="19.78" y2="4.22"></line>
                </svg>
                <span>Light Mode</span>
            `;
        } else {
            themeToggle.innerHTML = `
                <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z"></path>
                </svg>
                <span>Dark Mode</span>
            `;
        }
    });
}

// Mobile menu toggle
function initMobileMenu() {
    const menuToggle = document.querySelector('.mobile-menu-toggle');
    const navContainer = document.querySelector('.nav-container');

    if (!menuToggle || !navContainer) return;

    menuToggle.addEventListener('click', () => {
        navContainer.classList.toggle('active');
    });
}

// Navigation links
function initNavLinks() {
    const navLinks = document.querySelectorAll('.nav-link');
    const aboutSection = document.getElementById('about');
    const contactSection = document.getElementById('contact');

    navLinks.forEach(link => {
        link.addEventListener('click', function(e) {
            if (this.getAttribute('href') === '#about') {
                e.preventDefault();
                if (aboutSection) {
                    aboutSection.style.display = 'block';
                    contactSection.style.display = 'none';

                    // Scroll to about section
                    aboutSection.scrollIntoView({ behavior: 'smooth' });
                }
            } else if (this.getAttribute('href') === '#contact') {
                e.preventDefault();
                if (contactSection) {
                    contactSection.style.display = 'block';
                    aboutSection.style.display = 'none';

                    // Scroll to contact section
                    contactSection.scrollIntoView({ behavior: 'smooth' });
                }
            }
        });
    });
}

// Enhanced Lightbox functionality
function initLightbox() {
    const photoCards = document.querySelectorAll('.photo-card');
    if (!photoCards.length) return;

    // Check if lightbox element exists, if not create it
    let lightbox = document.querySelector('.lightbox');
    if (!lightbox) {
        lightbox = createLightboxElement();
        document.body.appendChild(lightbox);
    }

    const lightboxImg = document.querySelector('.lightbox-img');
    const lightboxCaption = document.querySelector('.lightbox-caption');
    const lightboxDate = document.querySelector('.lightbox-date');
    const lightboxLocation = document.querySelector('.lightbox-location');
    const lightboxMetadata = document.querySelector('.lightbox-metadata');
    const lightboxCopyright = document.querySelector('.lightbox-copyright');
    const lightboxClose = document.querySelector('.lightbox-close');
    const lightboxPrev = document.querySelector('.lightbox-prev');
    const lightboxNext = document.querySelector('.lightbox-next');
    const lightboxCounter = document.querySelector('.lightbox-counter');
    const lightboxLoading = document.querySelector('.lightbox-loading');
    const lightboxFullscreen = document.querySelector('.lightbox-fullscreen');

    let currentIndex = 0;
    let isFullscreen = false;

    // Add counter element
    if (!lightboxCounter && lightbox) {
        const counter = document.createElement('div');
        counter.className = 'lightbox-counter';
        lightbox.appendChild(counter);
    }

    // Preload adjacent images for smoother navigation
    function preloadAdjacentImages(index) {
        if (!galleryData || !galleryData.length) return;

        const totalImages = galleryData.length;

        // Preload next image
        const nextIndex = (index + 1) % totalImages;
        const nextImage = new Image();
        nextImage.src = galleryData[nextIndex].imageUrl;

        // Preload previous image
        const prevIndex = (index - 1 + totalImages) % totalImages;
        const prevImage = new Image();
        prevImage.src = galleryData[prevIndex].imageUrl;
    }

    // Open lightbox when clicking on a photo card
    photoCards.forEach(card => {
        card.addEventListener('click', function() {
            currentIndex = parseInt(card.dataset.index);
            showLightboxImage(currentIndex);
            lightbox.classList.add('active');
            document.body.style.overflow = 'hidden';

            // Preload adjacent images
            preloadAdjacentImages(currentIndex);
        });
    });

    // Close lightbox
    lightboxClose.addEventListener('click', function() {
        closeLightbox();
    });

    // Function to close lightbox
    function closeLightbox() {
        lightbox.classList.remove('active');
        document.body.style.overflow = '';

        // Exit fullscreen if active
        if (isFullscreen && document.exitFullscreen) {
            document.exitFullscreen();
            isFullscreen = false;
            lightbox.classList.remove('fullscreen');
        }
    }

    // Next image
    lightboxNext.addEventListener('click', function() {
        if (!galleryData || !galleryData.length) return;
        goToNextImage();
    });

    function goToNextImage() {
        if (lightboxLoading) lightboxLoading.classList.add('active');
        currentIndex = (currentIndex + 1) % galleryData.length;
        showLightboxImage(currentIndex);
        preloadAdjacentImages(currentIndex);
    }

    // Previous image
    lightboxPrev.addEventListener('click', function() {
        if (!galleryData || !galleryData.length) return;
        goToPrevImage();
    });

    function goToPrevImage() {
        if (lightboxLoading) lightboxLoading.classList.add('active');
        currentIndex = (currentIndex - 1 + galleryData.length) % galleryData.length;
        showLightboxImage(currentIndex);
        preloadAdjacentImages(currentIndex);
    }

    // Toggle fullscreen
    if (lightboxFullscreen) {
        lightboxFullscreen.addEventListener('click', function() {
            toggleFullscreen();
        });
    }

    function toggleFullscreen() {
        if (!isFullscreen) {
            if (lightbox.requestFullscreen) {
                lightbox.requestFullscreen();
            } else if (lightbox.webkitRequestFullscreen) {
                lightbox.webkitRequestFullscreen();
            } else if (lightbox.msRequestFullscreen) {
                lightbox.msRequestFullscreen();
            }
            isFullscreen = true;
            lightbox.classList.add('fullscreen');
        } else {
            if (document.exitFullscreen) {
                document.exitFullscreen();
            } else if (document.webkitExitFullscreen) {
                document.webkitExitFullscreen();
            } else if (document.msExitFullscreen) {
                document.msExitFullscreen();
            }
            isFullscreen = false;
            lightbox.classList.remove('fullscreen');
        }
    }

    // Close lightbox when clicking outside the image
    lightbox.addEventListener('click', function(e) {
        if (e.target === lightbox) {
            closeLightbox();
        }
    });

    // Keyboard navigation
    document.addEventListener('keydown', function(e) {
        if (!lightbox.classList.contains('active')) return;

        if (e.key === 'Escape') {
            closeLightbox();
        } else if (e.key === 'ArrowRight') {
            goToNextImage();
        } else if (e.key === 'ArrowLeft') {
            goToPrevImage();
        } else if (e.key === 'f') {
            toggleFullscreen();
        }
    });

    // Touch swipe support
    let touchStartX = 0;
    let touchEndX = 0;

    lightbox.addEventListener('touchstart', function(e) {
        touchStartX = e.changedTouches[0].screenX;
    }, false);

    lightbox.addEventListener('touchend', function(e) {
        touchEndX = e.changedTouches[0].screenX;
        handleSwipe();
    }, false);

    function handleSwipe() {
        const swipeThreshold = 50;
        if (touchEndX < touchStartX - swipeThreshold) {
            // Swipe left - go to next image
            goToNextImage();
        } else if (touchEndX > touchStartX + swipeThreshold) {
            // Swipe right - go to previous image
            goToPrevImage();
        }
    }

    // Function to display the current image in the lightbox
    function showLightboxImage(index) {
        if (!galleryData || !galleryData.length) return;

        const photo = galleryData[index];

        // Update counter
        if (lightboxCounter) {
            lightboxCounter.textContent = `${index + 1} / ${galleryData.length}`;
        }

        // Set image source
        lightboxImg.src = photo.imageUrl;
        lightboxImg.alt = photo.title || 'Photo ' + (index + 1);

        // When image is loaded, hide loading indicator
        lightboxImg.onload = function() {
            if (lightboxLoading) lightboxLoading.classList.remove('active');
        };

        // Set title caption
        lightboxCaption.textContent = photo.title || '';

        // Create sections for better organization
        const detailsContainer = document.querySelector('.lightbox-details');

        // Clear existing sections
        const existingSections = detailsContainer.querySelectorAll('.lightbox-details-section');
        existingSections.forEach(section => section.remove());

        // Basic Information Section (Date and Location)
        const basicInfoSection = document.createElement('div');
        basicInfoSection.className = 'lightbox-details-section';

        // Set date with icon
        if (photo.captureDate) {
            lightboxDate.innerHTML = `
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <rect x="3" y="4" width="18" height="18" rx="2" ry="2"></rect>
                    <line x1="16" y1="2" x2="16" y2="6"></line>
                    <line x1="8" y1="2" x2="8" y2="6"></line>
                    <line x1="3" y1="10" x2="21" y2="10"></line>
                </svg>
                ${photo.captureDate}
            `;
            lightboxDate.style.display = 'flex';
            basicInfoSection.appendChild(lightboxDate.cloneNode(true));
        } else {
            lightboxDate.style.display = 'none';
        }

        // Set location
        if (photo.location && (photo.location.city || photo.location.country)) {
            let locationText = '';
            if (photo.location.city) locationText += photo.location.city;
            if (photo.location.city && photo.location.country) locationText += ', ';
            if (photo.location.country) locationText += photo.location.country;

            lightboxLocation.innerHTML = `
                <svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M12 2a6 6 0 0 0-6 6c0 4 6 10 6 10s6-6 6-10a6 6 0 0 0-6-6z"></path>
                    <circle cx="12" cy="8" r="2"></circle>
                </svg>
                ${locationText}
            `;
            lightboxLocation.style.display = 'flex';
            basicInfoSection.appendChild(lightboxLocation.cloneNode(true));
        } else {
            lightboxLocation.style.display = 'none';
        }

        // Only add the section if it has content
        if (basicInfoSection.children.length > 0) {
            detailsContainer.appendChild(basicInfoSection);
        }

        // Technical Details Section
        let metadataHTML = '';

        if (photo.camera && photo.camera.trim() !== '') {
            metadataHTML += '<span>' + photo.camera + '</span>';
        }

        if (photo.lens && photo.lens.trim() !== '') {
            metadataHTML += '<span>' + photo.lens + '</span>';
        }

        if (photo.aperture && photo.aperture.trim() !== '') {
            metadataHTML += '<span>' + photo.aperture + '</span>';
        }

        if (photo.shutterSpeed && photo.shutterSpeed.trim() !== '') {
            metadataHTML += '<span>' + photo.shutterSpeed + '</span>';
        }

        if (photo.iso) {
            metadataHTML += '<span>ISO ' + photo.iso + '</span>';
        }

        if (photo.focalLength && photo.focalLength.trim() !== '') {
            metadataHTML += '<span>' + photo.focalLength + '</span>';
        }

        if (metadataHTML) {
            const techDetailsSection = document.createElement('div');
            techDetailsSection.className = 'lightbox-details-section';

            const metadataElement = document.createElement('div');
            metadataElement.className = 'lightbox-metadata';
            metadataElement.innerHTML = metadataHTML;

            techDetailsSection.appendChild(metadataElement);
            detailsContainer.appendChild(techDetailsSection);
        } else {
            lightboxMetadata.innerHTML = '';
        }

        // Set copyright
        if (photo.copyright && photo.copyright.trim() !== '') {
            lightboxCopyright.textContent = photo.copyright;
            lightboxCopyright.style.display = 'block';
        } else {
            lightboxCopyright.style.display = 'none';
        }
    }
}

// Create the lightbox element if it doesn't exist
function createLightboxElement() {
    const lightbox = document.createElement('div');
    lightbox.className = 'lightbox';
    lightbox.innerHTML = `
        <button class="lightbox-close" aria-label="Close lightbox">
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <line x1="18" y1="6" x2="6" y2="18"></line>
                <line x1="6" y1="6" x2="18" y2="18"></line>
            </svg>
        </button>
        <button class="lightbox-fullscreen" aria-label="Toggle fullscreen">
            <svg xmlns="http://www.w3.org/2000/svg" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <path d="M8 3H5a2 2 0 0 0-2 2v3m18 0V5a2 2 0 0 0-2-2h-3m0 18h3a2 2 0 0 0 2-2v-3M3 16v3a2 2 0 0 0 2 2h3"></path>
            </svg>
        </button>
        <div class="lightbox-content">
            <div class="lightbox-image-container">
                <img src="" alt="" class="lightbox-img">
                <div class="lightbox-loading"></div>
            </div>
            <div class="lightbox-details">
                <div class="lightbox-caption"></div>
                <div class="lightbox-date"></div>
                <div class="lightbox-location"></div>
                <div class="lightbox-metadata"></div>
                <div class="lightbox-copyright"></div>
            </div>
        </div>
        <button class="lightbox-prev" aria-label="Previous image">
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <polyline points="15 18 9 12 15 6"></polyline>
            </svg>
        </button>
        <button class="lightbox-next" aria-label="Next image">
            <svg xmlns="http://www.w3.org/2000/svg" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                <polyline points="9 18 15 12 9 6"></polyline>
            </svg>
        </button>
        <div class="lightbox-counter"></div>
    `;
    return lightbox;
}
