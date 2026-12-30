import { once } from 'node:events';
import type { Server } from 'node:http';
import type { AddressInfo } from 'node:net';
import { networkInterfaces } from 'node:os';

const build = './build/index.js'; // in a variable, because the type check runs without a build
const { server } = (await import(build)) as { server: Server };
if (!server.listening) await once(server, 'listening');

const { address, port } = server.address() as AddressInfo;
if (address === '0.0.0.0' || address === '::') {
	const network = Object.values(networkInterfaces())
		.flatMap((addresses) => addresses ?? [])
		.filter(({ family, internal }) => family === 'IPv4' && !internal);
	console.log(`On this computer: http://localhost:${port}`);
	for (const { address } of network) console.log(`On your phone:    http://${address}:${port}`);
}
