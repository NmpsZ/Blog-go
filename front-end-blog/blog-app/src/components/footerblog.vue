<template>
  <footer class="footer" id="contact">
    <div class="footer-top">
      <div class="footer-column">
        <h1>Horizon</h1>
        <p>Lorem ipsum dolor sit amet consectetur adipisicing elit. Nesciunt fugit, corrupti ab eaque eligendi maxime saepe reiciendis nulla quibusdam veniam.</p>
      </div>

      <div class="footer-column">
        <h1>About</h1>
        <a href="#">About Us</a>
        <a href="#">Blog</a>
        <a href="#">Career</a>
      </div>

      <div class="footer-column">
        <h1>Support</h1>
        <a href="#">Contact Us</a>
        <a href="#">Return</a>
        <a href="#">FAQ</a>
      </div>

      <div class="footer-column">
        <h1>Get Updates</h1>
        <form @submit.prevent="onSubscribe" class="subscribe-form">
        <div class="input-wrapper">
          <input type="email" placeholder="Enter your email" required />
          <button type="submit" class="inside-btn">Subscribe</button>
        </div>
      </form>

        <div class="social-links">
          <a href="#" class="social-btn"><i class="fab fa-instagram"></i></a>
          <a href="#" class="social-btn"><i class="fab fa-x-twitter"></i></a>
          <a href="#" class="social-btn"><i class="fab fa-facebook-f"></i></a>
          <a href="#" class="social-btn"><i class="fab fa-discord"></i></a>
          <a href="#" class="social-btn"><i class="fab fa-tiktok"></i></a>
        </div>
      </div>
    </div>

    <div class="footer-bottom">
      <div class="copyright">©2024 Horizon. All rights reserved.</div>
      <div class="footer-links">
        <a href="#">Privacy Policy</a>
        <a href="#">Terms of Service</a>
      </div>
    </div>
  </footer>
</template>

<script>
export default {
  name: "Footer",
  methods: {
    onSubscribe() {
      alert("Thanks for subscribing!");
    }
  }
};
</script>

<style scoped>
.footer {
  background-color: #222;
  color: white;
  padding: 40px 20px;
  display: flex;
  flex-direction: column;
  gap: 30px;
}
.footer-top {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 40px;
  width: 100%;
  margin-left: 20px;
}
.footer-column {
  display: flex;
  flex-direction: column;
}
.footer-column h1 {
  font-size: 1.2rem;
  margin-bottom: 15px;
}

.footer-column p {
  margin: 5px 0;
  font-size: 0.95rem;
  color: #ccc;
}

.footer-column a {
  color: #ccc;
  text-decoration: none;
  font-size: 0.95rem;
  margin-bottom: 12px;
  transition: color 0.3s ease;
}

.footer-column a:hover {
  color: white;
}

/* Subscribe */
.subscribe-form {
  margin-bottom: 20px;
}

.input-wrapper {
  position: relative;
  width: 100%;
  max-width: 320px;
}

.input-wrapper input {
  width: 100%;
  padding: 12px 100px 12px 15px;
  border-radius: 8px;
  border: 1px solid #999;
  background: #333;
  color: white;
  font-size: 0.95rem;
  box-sizing: border-box;
}

.inside-btn {
  position: absolute;
  top: 4px;
  right: 4px;
  bottom: 4px;
  padding: 0 16px;
  background-color: #fff;
  color: #000;
  font-weight: bold;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-size: 0.95rem;
  transition: background 0.3s ease;
  height: auto;
}

.inside-btn:hover {
  background-color: #e25500;
  color: white;
}

/* Social icons */
.social-links {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
  margin-top: 10px;
}

.social-btn {
  width: 40px;
  height: 40px;
  background: rgb(61, 61, 61);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 18px;
  text-decoration: none;
  transition: all 0.3s ease;
  border: 1px solid #ccc;
}

.social-btn:hover {
  background-color: #e25500;
  border-color: transparent;
}

.footer-bottom {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  border-top: 1px solid #333;
  padding-top: 20px;
}

.footer-links {
  display: flex;
  gap: 15px;
  margin-right: 100px;
}

.footer-links a {
  color: #ccc;
  text-decoration: none;
  font-size: 0.95rem;
  transition: color 0.3s ease;
}

.footer-links a:hover {
  color: white;
}

.copyright {
  color: #ccc;
  font-size: 0.95rem;
  margin-left:12px ;
}

@media (max-width: 1440px) {
  .footer-links {
    margin-right: 0px;
  }

}

/* Large Tablet/Small Desktop */
@media (max-width: 1024px) and (min-width: 769px) {
  .footer-links {
    margin-right: -15px;
  }

  .input-wrapper {
    max-width: 300px;
  }

  .input-wrapper input {
    padding: 12px 80px 12px 15px;
  }

  .inside-btn {
    padding: 0 8px;
    font-size: 0.7rem;
  }
}
/* Tablet */
@media (max-width: 768px) and (min-width: 601px) {
  .footer-top {
    grid-template-columns: repeat(2, 1fr);
    gap: 35px;
    margin-left: 10px;
  }

  .input-wrapper {
    max-width: 280px;
  }

  .input-wrapper input {
    padding: 11px 90px 11px 14px;
  }

  .inside-btn {
    padding: 0 12px;
    font-size: 0.9rem;
  }

  .footer-links {
    margin-right: 120px;
  }
}

/* Mobile */
@media (max-width: 600px) {
  .footer-top {
    grid-template-columns: 1fr;
    gap: 30px;
    margin-left: 0;
  }

  .footer-column {
    align-items: flex-start;
  }

  .footer-column p{
    width: 80%;
  }

  .input-wrapper {
    max-width: 100%;
  }

  .input-wrapper input {
    font-size: 0.9rem;
    padding: 10px 80px 10px 12px;
  }

  .inside-btn {
    padding: 0 8px;
    font-size: 0.8rem;
    top: 3px;
    right: 3px;
    bottom: 3px;
  }

  .footer-bottom {
    flex-direction: column;
    align-items: flex-start;
    gap: 10px;
    margin-left: 0;
  }

  .footer-links {
    flex-direction: column;
    gap: 8px;
    margin-right: 0;
    margin-top: 10px;
  }

  .copyright{
    margin-left:0;
  }
}
</style>