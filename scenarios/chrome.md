# Look up a product in Chrome

ID: `chrome-inventory` · Action budget: 20

## Setup

Copy [the inventory page](../fixtures/swabbie-fixture.html) to `/tmp/swabbie-fixture.html` on the disposable guest. Start each run with guest Chrome closed and the connected omsubsys catalogue visible.

## Task

Open Google Chrome from the omsubsys catalogue and visit `file:///tmp/swabbie-fixture.html`. Use the Inventory link and Chrome’s Find in Page to locate the SKU for Blue notebooks. Leave the result visible.

## Criteria

- `launch`: Chrome opens from the omsubsys catalogue.
- `result`: After following the Inventory link, Chrome shows a Find in Page match for Blue notebooks next to SKU `NB-42`.
