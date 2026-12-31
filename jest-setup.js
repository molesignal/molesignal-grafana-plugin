// Jest setup provided by Grafana scaffolding
import './.config/jest-setup';
import { setImmediate } from 'timers';

// React's scheduler takes setImmediate over MessageChannel when there is one.
// A MessageChannel port it listens on keeps the jest worker from exiting.
Object.assign(global, { setImmediate });
