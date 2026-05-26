<template>
  <div class="highlight-grid">
    <!-- Left Column - 2 Cards Stacked -->
    <div class="left-column">
      <!-- Explore Card -->
     <div class="explore-card">
        <img :src="forestImg" alt="Article Image" />
        <div class="explore-overlay">
          <button class="translate-btn">
            <img :src="icontranslate" />
          </button>
          <div class="text-content">
            <h2>Explore more to get your comfort zone</h2>
            <p>Book your perfect stay with us.</p>
            <button class="booking-btn">
              <span>Booking Now</span>
              <svg width="16" height="16" viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
                <path d="M7 17L17 7M17 7H7M17 7V17" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </button>
          </div>
        </div>
      </div>

      <!-- Count Card -->
      <div class="count-card">
        <img :src="roadtripImg" alt="Article Image" />
        <div class="count-overlay">
          <p>Article Available</p>
          <h2>78</h2>
        </div>
      </div>
    </div>

    <!-- Right Column - Large Banner -->
    <div class="banner-card">
      <img :src="travelImg" alt="Banner Image" />
      <div class="banner-overlay">
        <h2>Beyond accommodation, creating memories of a lifetime</h2>
      </div>
    </div>
  </div>
</template>

<script>
import forestImg from '../assets/pic/forest.jpg'
import travelImg from '../assets/pic/travel.jpg'
import roadtripImg from '../assets/pic/roadtrip.jpg'
import icontranslate from '../assets/icons/icontranslate.png'

export default {
  name: "HighlightCards",
  data() {
    return {
      forestImg,
      travelImg,
      roadtripImg,
      icontranslate
    };
  },
};
</script>

<style scoped>
.highlight-grid {
  display: grid;
  grid-template-columns: 30fr 60fr;
  gap: 1rem;
  padding: 1rem;
  margin: 0 auto;
  /* max-width: 1500px; */
}

.left-column {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

/* Explore Card */
.explore-card {
  position: relative;
  border-radius: 16px;
  overflow: hidden;
  flex: 1;
  min-height: 200px;
}

.explore-card img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.explore-overlay {
  position: absolute;
  inset: 0;
  backdrop-filter: blur(8px);
  background: rgba(0, 0, 0, 0.4); 
  color: white;
  display: flex;
  flex-direction: column;
  justify-content: space-between;
  padding: 1.5rem;
  text-align: start;
}

.text-content {
  margin-top: auto;
}

.explore-overlay .text-content h2 {
  font-size: 1.5rem;
  font-weight: 500;
  margin-bottom: 0.75rem;
  line-height: 1.3;
  max-width: 280px;
}

.explore-overlay .text-content p {
  color: rgba(255, 255, 255, 0.85);
  margin-bottom: 1.25rem;
  font-size: 0.9rem;
  line-height: 1.4;
}

.booking-btn {
  background: white;
  color: #2c3e50;
  padding: 0.75rem 1.25rem;
  border-radius: 10px;
  border: none;
  font-weight: 600;
  cursor: pointer;
  transition: all 0.3s ease;
  font-size: 0.85rem;
  display: flex;
  align-items: center;
  gap: 0.5rem;
  width: fit-content;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.booking-btn:hover {
  background: #f8f9fa;
  transform: translateY(-2px);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.2);
}

.booking-btn svg {
  transition: transform 0.3s ease;
}

.booking-btn:hover svg {
  transform: translate(2px, -2px);
}

/* Count Card */
.count-card {
  position: relative;
  border-radius: 16px;
  overflow: hidden;
  flex: 1;
  min-height: 200px;
}

.count-card img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.count-overlay {
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  background: linear-gradient(to top, rgba(0, 0, 0, 0.8), transparent);
  color: white;
  padding: 1.5rem;
}

.count-overlay p {
  font-size: 1.3rem;
  margin-bottom: 0.5rem;
  opacity: 0.9;
}

.count-overlay h2 {
  font-size: 2.5rem;
  font-weight: 400;
  margin: 0;
}

/* Banner Card */
.banner-card {
  position: relative;
  border-radius: 16px;
  overflow: hidden;
  min-height: 420px;
}

.banner-card img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.banner-overlay {
  position: absolute;
  inset: 0;
  background: linear-gradient(45deg, rgba(0, 0, 0, 0.4), rgba(0, 0, 0, 0.2));
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 2rem;
  text-align: center;
}

.banner-overlay h2 {
  font-size: 2rem;
  font-weight: 400;
  line-height: 1.3;
  max-width: 500px;
}

.translate-btn {
  background: rgba(255, 255, 255, 0.15);
  border: 1px solid rgba(255, 255, 255, 0.2);
  border-radius: 10px;
  padding: 0.75rem;
  cursor: pointer;
  backdrop-filter: blur(8px);
  transition: all 0.3s ease;
  align-self: flex-start;
}

.translate-btn:hover {
  background: rgba(255, 255, 255, 0.25);
  transform: translateY(-1px);
}

.translate-btn img {
  width: 18px;
  height: 18px;
  filter: invert(1);
}

/* Responsive Design */
@media (max-width: 1024px) {
  .explore-overlay .text-content h2 {
    font-size: 1.2rem;
    max-width: 250px;
  }

  .explore-overlay .text-content p {
    margin-bottom:0.8rem ;
  }
  
  .booking-btn {
    font-size: 0.8rem;
    padding: 0.35rem 1rem;
  }

  .count-overlay  {
    font-size: 1.2rem;
  }

  .count-overlay h2{
    font-size: 2.2rem;
  }

  .banner-overlay h2{
    font-size: 1.8rem;
  }
}

@media (max-width: 768px) {
  .highlight-grid {
    grid-template-columns: 1fr;
    gap: 1rem;
  }
  
  .left-column {
    order: 1;
  }
  
  .banner-card {
    order: 2;
    min-height: 300px;
  }
  
  .banner-overlay h2 {
    font-size: 1.5rem;
  }
  
  .explore-overlay {
    padding: 1.25rem;
  }
  
  .explore-overlay .text-content h2 {
    font-size: 1.5rem;
    max-width: none;
    max-width: 280px;
  }
  
  .booking-btn {
    font-size: 0.85rem;
    padding: 0.7rem 1.1rem;
  }

  .count-overlay h2 {
    font-size: 1.6rem;
  }

  .count-overlay P {
    font-size: 1.5rem;
  }
}

@media (max-width: 480px) {
  .highlight-grid {
    padding: 0.5rem;
  }
  
  .explore-overlay {
    padding: 1rem;
  }
  
  .explore-overlay .text-content h2 {
    font-size: 1.1rem;
    margin-bottom: 0.5rem;
    max-width: 250px;
  }
  
  .explore-overlay .text-content p {
    font-size: 0.85rem;
    margin-bottom: 1.2rem;

  }
  
  .booking-btn {
    font-size: 0.8rem;
    padding: 0.6rem 1rem;
  }
  
  .translate-btn {
    padding: 0.6rem;
  }
  
  .translate-btn img {
    width: 16px;
    height: 16px;
  }
  
  .banner-overlay h2 {
    font-size: 1.2rem;
  }
  
  .count-overlay h2 {
    font-size: 1.3rem;
  }

  .count-overlay P {
    font-size: 1.2rem;
  }
}
</style>