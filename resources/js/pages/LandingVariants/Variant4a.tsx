import hero from '../../../images/landing/serial-launch.webp';
import scene from '../../../images/landing/serial-standoff.webp';
import { RETURN_TO_SPACE, type LandingArt } from '../../components/landing/content';
import { SerialLanding } from '../../components/landing/SerialLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'Colonists cheer as a red and yellow finned rocket blasts off from a settlement built of salvaged hull plates.',
    },
    scene: { src: scene, alt: 'A patched red rocket and a sleek blue ship meet nose to nose beside a ringed planet.' },
    sceneSection: 'Someone else may still be out there',
};

export default function Variant4a() {
    return (
        <SerialLanding variant="4a" content={RETURN_TO_SPACE} art={ART} tagline="The long climb back to the stars!" />
    );
}
