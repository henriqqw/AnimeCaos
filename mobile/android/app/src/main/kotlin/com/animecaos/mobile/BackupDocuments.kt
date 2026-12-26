package com.animecaos.mobile

import android.net.Uri
import android.widget.Toast
import androidx.activity.ComponentActivity
import androidx.activity.result.contract.ActivityResultContracts
import java.io.File
import java.io.InputStream
import java.io.OutputStream
import org.json.JSONObject

// Moves a backup between the app's private folder, where Go reads and writes
// it, and the document the user picks. The app never gets access to a folder
// of the device.
internal class BackupDocuments(private val activity: ComponentActivity) {
    private val app = activity.application as AnimeCaosApplication
    private val folder = File(activity.filesDir, "mobile/backup")
    private val save = activity.registerForActivityResult(ActivityResultContracts.CreateDocument("application/json"), ::copyOut)
    private val open = activity.registerForActivityResult(ActivityResultContracts.OpenDocument(), ::copyIn)

    fun offerSave(event: JSONObject?) {
        val name = event?.optString("name").orEmpty().ifBlank { "AnimeCaos-backup.json" }
        runCatching { save.launch(name) }.onFailure { notify("Nenhum app de arquivos disponível para salvar o backup.") }
    }

    fun offerOpen() {
        // Some file apps do not know the JSON type and would hide the backup.
        runCatching { open.launch(arrayOf("application/json", "application/octet-stream", "text/*")) }
            .onFailure { notify("Nenhum app de arquivos disponível para abrir o backup.") }
    }

    private fun copyOut(target: Uri?) {
        val source = File(folder, "export.json")
        if (target == null) {
            source.delete()
            return
        }
        app.runInBackground(
            work = {
                val output = activity.contentResolver.openOutputStream(target, "wt") ?: error("documento indisponível")
                output.use { source.inputStream().use { input -> input.copyTo(it) } }
                source.delete()
            },
            done = { result ->
                notify(if (result.isSuccess) "Backup salvo." else "Não foi possível salvar o backup nesse local.")
            },
        )
    }

    private fun copyIn(source: Uri?) {
        if (source == null) return
        app.runInBackground(
            work = {
                folder.mkdirs()
                val input = activity.contentResolver.openInputStream(source) ?: error("documento indisponível")
                input.use { File(folder, IMPORT_NAME).outputStream().use { output -> it.copyAtMost(output, MAX_BYTES) } }
            },
            done = { result ->
                if (result.isFailure) {
                    notify("Não foi possível ler esse arquivo.")
                } else {
                    // Go answers the interface with backup.restored or backup.failed.
                    app.callEngineAsync("backup.restore", JSONObject().put("name", IMPORT_NAME)) { }
                }
            },
        )
    }

    private fun InputStream.copyAtMost(output: OutputStream, limit: Long) {
        val buffer = ByteArray(64 * 1024)
        var total = 0L
        while (true) {
            val read = read(buffer)
            if (read < 0) return
            total += read
            require(total <= limit) { "arquivo grande demais" }
            output.write(buffer, 0, read)
        }
    }

    private fun notify(message: String) = Toast.makeText(app, message, Toast.LENGTH_LONG).show()

    private companion object {
        const val IMPORT_NAME = "import.json"
        const val MAX_BYTES = 65L * 1024 * 1024
    }
}
