import hero from '../../../images/landing/serial-empty-town.webp';
import scene from '../../../images/landing/serial-mess-hall.webp';
import { VANISHED, type LandingArt } from '../../components/landing/content';
import { SerialLanding } from '../../components/landing/SerialLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'A landing party halts at the edge of a deserted colony town with its doors hanging open.',
    },
    scene: {
        src: scene,
        alt: 'A lamp beam sweeps a dusty dinner table still set for people who never came back.',
    },
    sceneSection: 'They do not',
};

export default function Variant2a() {
    return <SerialLanding variant="2a" content={VANISHED} art={ART} tagline="The mystery of the empty world!" />;
}
