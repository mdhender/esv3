import hero from '../../../images/landing/serial-awakening.webp';
import scene from '../../../images/landing/serial-viewscreen.webp';
import { AWAKENING, type LandingArt } from '../../components/landing/content';
import { SerialLanding } from '../../components/landing/SerialLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'A crew member climbs out of a glass sleep capsule as red klaxon lights flash and other colonists wake behind him.',
    },
    scene: {
        src: scene,
        alt: 'Three officers study a viewscreen showing silent factories and mines with nobody in sight.',
    },
    sceneSection: 'Then the planetary scans come back',
};

export default function Variant1a() {
    return <SerialLanding variant="1a" content={AWAKENING} art={ART} tagline="Adrift above a silent world!" />;
}
