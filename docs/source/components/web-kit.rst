Web Kit companion
=================

Web Kit 2.4.2 is an optional Chromium Manifest V3 extension. Its popup
uses the compact workspace header and status badges. The dark
theme, dagger emblem and Inter fonts ship in the ZIP and work offline. The bundled
demo uses the full workspace menu. **Reports**, **Recorder** and **Sequence**
move keyboard focus within the selected document. Moving focus gives no consent
to record or replay. Open **Manage connections** in the paired popup to return
to the management application.

Pair a read-only popup
----------------------

#. Use the reviewed ``companion.zip`` or build a local copy with
   ``npm test`` and ``npm run build`` in the Web Kit checkout.
   The build writes ``dist/companion.zip``. Extract it into an empty
   directory. In the extensions page of a fresh Chromium test profile, enable
   developer mode if permitted and choose **Load unpacked**. Select the
   directory containing ``manifest.json``.
#. In :doc:`management`, open **Connections**. In the **Web Kit** card,
   choose **Copy address**, then **Create code**.
   The single-use code expires after two minutes. Keep it out of screenshots.
#. In **Local pairing**, paste the copied numeric loopback base.
   Keep the prefix and trailing slash. Enter the code, then choose **Pair**.
#. Verify the project and follow a run link. A denied or expired grant clears
   old links. **Manage connections** returns to the same project.
   **Revoke access** invalidates the pending code and all Web Kit grants
   in that project. Refresh the popup to verify that links have disappeared.
   Pair again if the browser restarts the extension worker. The grant count
   is a count of valid permissions, even if a popup has closed.

Record the bundled demo
-----------------------

Open **Open recording demo**. Select **Record**, choose **Reports**, select
**This month**, then click **Assert Summary visible**. **Pause** excludes
interactions until you resume. **Stop** ends recording and leaves the draft
available for review.

For a text draft, enter “Open Reports, select This month, then wait for
Summary” and choose **Preview draft**. The demo also recognizes its predefined
Turkish equivalent. The interface remains in English.

Check the ordered steps, choose **Approve**, then **Replay once**. A completed
replay reports an ID, duration, state and error class for each step. An ambiguous
target stops playback and highlights the controls. Switching tabs, editing or
stopping requires new approval. **Revoke demo access** clears the draft and
results independently of the read-only status connection.

The recorder operates on the bundled demo tab only. It accepts the fixed view,
filter and visibility actions above. Recording excludes requests, credentials,
free-form scripts and other sites.
