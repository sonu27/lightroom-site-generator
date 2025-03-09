// Lightbox functionality
document.addEventListener('DOMContentLoaded', function() {
    const photoCards = document.querySelectorAll('.photo-card');
    const lightbox = document.querySelector('.lightbox');
    const lightboxImg = document.querySelector('.lightbox-img');
    const lightboxCaption = document.querySelector('.lightbox-caption');
    const lightboxDate = document.querySelector('.lightbox-date');
    const lightboxLocation = document.querySelector('.lightbox-location');
    const lightboxMetadata = document.querySelector('.lightbox-metadata');
    const lightboxCopyright = document.querySelector('.lightbox-copyright');
    const lightboxClose = document.querySelector('.lightbox-close');
    const lightboxPrev = document.querySelector('.lightbox-prev');
    const lightboxNext = document.querySelector('.lightbox-next');
    
    let currentIndex = 0;
    
    // Open lightbox when clicking on a photo card
    photoCards.forEach(card => {
        card.addEventListener('click', function() {
            currentIndex = parseInt(card.dataset.index);
            showLightboxImage(currentIndex);
            lightbox.classList.add('active');
            document.body.style.overflow = 'hidden';
        });
    });
    
    // Close lightbox
    lightboxClose.addEventListener('click', function() {
        lightbox.classList.remove('active');
        document.body.style.overflow = '';
    });
    
    // Next image
    lightboxNext.addEventListener('click', function() {
        currentIndex = (currentIndex + 1) % galleryData.length;
        showLightboxImage(currentIndex);
    });
    
    // Previous image
    lightboxPrev.addEventListener('click', function() {
        currentIndex = (currentIndex - 1 + galleryData.length) % galleryData.length;
        showLightboxImage(currentIndex);
    });
    
    // Close lightbox when clicking outside the image
    lightbox.addEventListener('click', function(e) {
        if (e.target === lightbox) {
            lightbox.classList.remove('active');
            document.body.style.overflow = '';
        }
    });
    
    // Keyboard navigation
    document.addEventListener('keydown', function(e) {
        if (!lightbox.classList.contains('active')) return;
        
        if (e.key === 'Escape') {
            lightbox.classList.remove('active');
            document.body.style.overflow = '';
        } else if (e.key === 'ArrowRight') {
            currentIndex = (currentIndex + 1) % galleryData.length;
            showLightboxImage(currentIndex);
        } else if (e.key === 'ArrowLeft') {
            currentIndex = (currentIndex - 1 + galleryData.length) % galleryData.length;
            showLightboxImage(currentIndex);
        }
    });
    
    // Function to display the current image in the lightbox
    function showLightboxImage(index) {
        const photo = galleryData[index];
        
        // Set image source
        lightboxImg.src = photo.imageUrl;
        lightboxImg.alt = photo.title || 'Photo ' + (index + 1);
        
        // Set title caption
        lightboxCaption.textContent = photo.title || '';
        
        // Set date
        if (photo.captureDate) {
            lightboxDate.textContent = photo.captureDate;
            lightboxDate.style.display = 'block';
        } else {
            lightboxDate.style.display = 'none';
        }
        
        // Set location
        if (photo.location && (photo.location.city || photo.location.country)) {
            let locationText = '';
            if (photo.location.city) locationText += photo.location.city;
            if (photo.location.city && photo.location.country) locationText += ', ';
            if (photo.location.country) locationText += photo.location.country;
            
            lightboxLocation.innerHTML = '<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 2a6 6 0 0 0-6 6c0 4 6 10 6 10s6-6 6-10a6 6 0 0 0-6-6z"></path><circle cx="12" cy="8" r="2"></circle></svg>' + locationText;
            lightboxLocation.style.display = 'flex';
        } else {
            lightboxLocation.style.display = 'none';
        }
        
        // Set metadata
        let metadataHTML = '';
        
        if (photo.camera) {
            metadataHTML += '<span>' + photo.camera + '</span>';
        }
        
        if (photo.lens) {
            metadataHTML += '<span>' + photo.lens + '</span>';
        }
        
        if (photo.aperture) {
            metadataHTML += '<span>' + photo.aperture + '</span>';
        }
        
        if (photo.shutterSpeed) {
            metadataHTML += '<span>' + photo.shutterSpeed + '</span>';
        }
        
        if (photo.iso) {
            metadataHTML += '<span>ISO ' + photo.iso + '</span>';
        }
        
        if (photo.focalLength) {
            metadataHTML += '<span>' + photo.focalLength + '</span>';
        }
        
        lightboxMetadata.innerHTML = metadataHTML;
        
        // Set copyright
        if (photo.copyright) {
            lightboxCopyright.textContent = photo.copyright;
            lightboxCopyright.style.display = 'block';
        } else {
            lightboxCopyright.style.display = 'none';
        }
    }
});
