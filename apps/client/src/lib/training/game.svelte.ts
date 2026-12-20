/**
 * A training game in progress: the simulated World in Svelte state, a clock that steps it, and
 * the guide's speech queue. Everything here is simulated (DECISIONS D-031).
 */
import { createWorld, nextHint, score, start, step } from './engine';
import { recordResult } from './progress.svelte';
import type { Mood, Scenario, Score, World } from './types';

export type Speed = 0 | 1 | 2 | 4;

export interface Line {
  mood: Mood;
  text: string;
}

export class Game {
  readonly scenario: Scenario;
  world = $state<World>() as World;
  speed = $state<Speed>(1);
  /** What Rolly says now, and what comes after. */
  line = $state<Line | null>(null);
  queue = $state<Line[]>([]);
  result = $state<(Score & { best: boolean }) | null>(null);

  #timer: ReturnType<typeof setInterval> | null = null;
  #lineTimer: ReturnType<typeof setTimeout> | null = null;

  constructor(scenario: Scenario) {
    this.scenario = scenario;
    this.world = createWorld(scenario);
    this.queue = scenario.intro.map((text, i) => ({
      mood: i === 0 ? 'happy' : 'idle',
      text
    }));
    this.#next();
  }

  get running() {
    return this.world.phase === 'running';
  }

  get over() {
    return this.world.phase === 'won' || this.world.phase === 'lost';
  }

  begin() {
    start(this.world, this.scenario);
    this.queue = [];
    this.line = null;
    this.#say({ mood: 'happy', text: "Clock's running. I'm right here if you need me." });
    this.setSpeed(1);
  }

  setSpeed(speed: Speed) {
    this.speed = speed;
    if (this.#timer) clearInterval(this.#timer);
    this.#timer = null;
    if (speed > 0 && this.running) {
      this.#timer = setInterval(() => this.tick(), 1000 / speed);
    }
  }

  togglePause() {
    this.setSpeed(this.speed === 0 ? 1 : 0);
  }

  /** Runs the simulation one step and handles what came out of it. */
  tick() {
    step(this.world, this.scenario);
    this.flush();
  }

  /** Call after any action on the world: forwards Rolly's lines and ends the game when over. */
  flush() {
    const said = this.world.said.splice(0);
    for (const l of said) this.#say(l);
    if (this.over && !this.result) this.#end();
  }

  hint() {
    this.#say({ mood: 'thinking', text: nextHint(this.world, this.scenario) });
  }

  /** Shows the next queued line, or nothing. */
  advance() {
    this.#next();
  }

  restart() {
    this.stop();
    this.world = createWorld(this.scenario);
    this.result = null;
    this.queue = this.scenario.intro.map((text) => ({ mood: 'idle' as Mood, text }));
    this.#next();
  }

  stop() {
    if (this.#timer) clearInterval(this.#timer);
    if (this.#lineTimer) clearTimeout(this.#lineTimer);
    this.#timer = null;
    this.#lineTimer = null;
  }

  #say(l: Line) {
    // Urgent lines jump the queue; the rest wait their turn.
    if (l.mood === 'panic' || !this.line) {
      if (this.line && this.line.mood !== 'panic') this.queue = [this.line, ...this.queue];
      this.#show(l);
    } else {
      // Only the newest waiting line is kept: older ones are usually out of date by then.
      this.queue = [l];
    }
  }

  #next() {
    const [first, ...rest] = this.queue;
    this.queue = rest;
    this.#show(first ?? null);
  }

  #show(l: Line | null) {
    this.line = l;
    if (this.#lineTimer) clearTimeout(this.#lineTimer);
    this.#lineTimer = null;
    // During play, lines move on by themselves so the bubble never blocks the board for long.
    if (l && this.world.phase === 'running') {
      const ms = Math.min(14000, 4000 + l.text.length * 45);
      this.#lineTimer = setTimeout(() => this.#next(), ms);
    }
  }

  #end() {
    this.setSpeed(0);
    const s = score(this.world, this.scenario);
    const best = recordResult(this.scenario.id, s);
    this.result = { ...s, best };
    this.queue = [];
    this.#show(
      this.world.phase === 'won'
        ? {
            mood: 'proud',
            text:
              s.stars === 3
                ? 'Flawless. I have nothing to add, and I always have something to add.'
                : 'Shift survived. Look at the score to see what would earn the next star.'
          }
        : {
            mood: 'worried',
            text: 'That one got away from us. Happens to everyone. Want to try again?'
          }
    );
  }
}
