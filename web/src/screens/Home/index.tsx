import React, { useState, useEffect } from 'react';
import useLandingStyles from '../../hooks/useLandingStyles';
import LandingLoader from '../../components/LandingLoader';
import { Navigation } from '../../components/Home/Navigation';
import { Header } from '../../components/Home/Header';
import { Features } from '../../components/Home/Features';
import { About } from '../../components/Home/About';
import { SKDBanner } from '../../components/Home/SKDBanner';
import { Services } from '../../components/Home/Services';
import { Gallery } from '../../components/Home/Galery';
import { ELibraryBanner } from '../../components/Home/ELibraryBanner';
import { Testimonials } from '../../components/Home/Testimonial';
import { CPNSSection } from '../../components/Home/CPNSSection';
import { Team } from '../../components/Home/Team';
import { Contact } from '../../components/Home/Contact';
import JsonData from '../../constants/data.json';
import SmoothScroll from 'smooth-scroll';
import './Home.css';
import '../../components/Home/Landing.css';
import useReveal from '../../hooks/useReveal';
import ScrollToHash from '../../components/Home/ScrollToHash';

export const scroll = new SmoothScroll('a[href*="#"]', {
  speed: 1000,
  speedAsDuration: true
});

const HomeScreen = () => {
  const landingReady = useLandingStyles();
  useReveal(landingReady);
  const [landingPageData, setLandingPageData] = useState<any>({});
  useEffect(() => {
    setLandingPageData(JsonData);
  }, []);

  if (!landingReady) {
    return <LandingLoader />;
  }

  return (
    <div>
      <ScrollToHash />
      <Navigation />
      <Header data={landingPageData.Header} />
      <SKDBanner />
      <CPNSSection />
      {/* <Features targetDate="2025-12-20 09:00:00" /> */}
      <About data={landingPageData.About} />
      <Services data={landingPageData.Services} />
      <ELibraryBanner />
      <Gallery />
      <Testimonials />
      <Team />
      <Contact data={landingPageData.Contact} />
    </div>
  );
};

export default HomeScreen;
