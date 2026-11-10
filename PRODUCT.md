# DeviceHub

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

React, TypeScript and Vite control surface; Go Hub and standalone desktop Worker; SQLite persistence. This follows the architecture discussed with the user before the explicit implementation request. Native iPad execution remains an intended extension and requires its own runtime.

## Users

An individual managing personal Windows, Linux, macOS, iPadOS, iOS and Android devices. The confirmed first workloads are Python, Shell, experiment scripts and GPU tasks.

## Product Purpose

Submit a task once, assign it to a compatible device, follow its real execution and retrieve results. AI may assist planning, adaptation, scheduling and diagnosis where useful.

## Operating Context

Keep the source, intermediate files, builds and releases under the project root. The first release runs locally. DeviceHub manages trusted personal machines and user-supplied executable code.

## Capabilities and Constraints

The first release must provide actual local execution, standalone Worker registration, existing key-based SSH integration, durable tasks, incremental logs, cancellation, artifacts, and an optional configured AI planning interface. Unsupported native iPad execution and automatic CUDA translation must be labeled as future work. Remote execution is a privileged capability: authenticate all control requests and keep the default listener on loopback.

## Product Principles

Execution evidence precedes claims. Preserve original scripts and record each attempt. Match declared device capabilities. AI produces reviewable plans; the scheduler validates resources and permissions. Maintain version history, iteration notes and reproducible verification.

## Open Decisions

DeviceHub is an implementation working name. No visual branding, API provider, remote deployment, native application distribution or production multi-user access has been selected by the user.
