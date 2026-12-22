import hero from '../../../images/landing/serial-salvage.webp';
import scene from '../../../images/landing/serial-council.webp';
import { SALVAGE, type LandingArt } from '../../components/landing/content';
import { SerialLanding } from '../../components/landing/SerialLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'Workers in brass space helmets cut apart the hull of their own red starship in orbit.',
    },
    scene: {
        src: scene,
        alt: 'A commander weighs a decision over a model of mines, factories and farms while her crew argue.',
    },
    sceneSection: 'Your orders, your consequences',
};

export default function Variant3a() {
    return <SerialLanding variant="3a" content={SALVAGE} art={ART} tagline="Too few hands! Too little time!" />;
}
