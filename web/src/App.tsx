import { useAppStore } from './store';
import { DeckDetail } from './components/DeckDetail';
import { DeckHome } from './components/DeckHome';
import { ToastViewport } from './components/Toast';

export default function App() {
  const currentDeckId = useAppStore((s) => s.currentDeckId);
  return (
    <div className="min-h-screen">
      {currentDeckId === null ? <DeckHome /> : <DeckDetail />}
      <ToastViewport />
    </div>
  );
}
