import hero from '../../../images/landing/deco-launch.webp';
import scene from '../../../images/landing/deco-pilot.webp';
import { RETURN_TO_SPACE, type LandingArt } from '../../components/landing/content';
import { DecoLanding } from '../../components/landing/DecoLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'A chrome and bronze rocket climbs into a giant sunburst above a thriving Art Deco colony.',
    },
    scene: {
        src: scene,
        alt: 'A pilot in a leather jacket and flying helmet looks across the stars at a distant ship.',
    },
    sceneSection: 'Someone else may still be out there',
};

export default function Variant4b() {
    return <DecoLanding variant="4b" content={RETURN_TO_SPACE} art={ART} />;
}
