using System;
using System.IO;
using System.Net.Mail;
using System.Text;

namespace BlazorWorkshop;

// Approximation of the RFC-822/MIME payload that System.Net.Mail puts on the
// SMTP wire for the MailMessage built by the lab code (Lab4.SendMessage.Build).
// Exact byte-for-byte equality with a live send is not claimed: SmtpClient picks
// 7bit/8bit/base64 per content and stamps Date/Message-ID at send time. Here the
// body and attachments are always base64, and Date is rendered at build time.
public static class Rfc822Renderer
{
    private const string Boundary = "=_NetLabsWorkshop";

    public static string Render(MailMessage mail)
    {
        var sb = new StringBuilder();
        sb.Append("Date: ").Append(DateTime.UtcNow.ToString("r", System.Globalization.CultureInfo.InvariantCulture)).AppendLine();
        if (mail.From is not null)
            sb.Append("From: ").AppendLine(mail.From.Address);
        sb.Append("To: ").AppendLine(string.Join(", ", mail.To));
        sb.Append("Subject: ").AppendLine(mail.Subject);
        sb.Append("MIME-Version: 1.0");

        if (mail.Attachments.Count == 0)
        {
            sb.AppendLine();
            sb.AppendLine("Content-Type: text/plain; charset=utf-8");
            sb.AppendLine("Content-Transfer-Encoding: base64");
            sb.AppendLine();
            sb.AppendLine(Base64Body(mail.Body));
            return sb.ToString();
        }

        sb.AppendLine();
        sb.Append("Content-Type: multipart/mixed; boundary=\"").Append(Boundary).Append('"');
        sb.AppendLine().Append("--").AppendLine(Boundary);

        sb.AppendLine("Content-Type: text/plain; charset=utf-8");
        sb.AppendLine("Content-Transfer-Encoding: base64");
        sb.AppendLine();
        sb.AppendLine(Base64Body(mail.Body));

        foreach (var part in mail.Attachments)
        {
            sb.Append("--").AppendLine(Boundary);
            sb.Append("Content-Type: ").Append(part.ContentType.MediaType);
            if (!string.IsNullOrEmpty(part.Name))
                sb.Append("; name=\"").Append(part.Name).Append('"');
            sb.AppendLine();
            sb.Append("Content-Disposition: attachment; filename=\"").Append(part.Name).AppendLine("\"");
            sb.AppendLine("Content-Transfer-Encoding: base64");
            sb.AppendLine();

            part.ContentStream.Position = 0;
            using var ms = new MemoryStream();
            part.ContentStream.CopyTo(ms);
            sb.AppendLine(Base64Block(Convert.ToBase64String(ms.ToArray())));
        }

        sb.Append("--").Append(Boundary).Append("--");
        return sb.ToString();
    }

    private static string Base64Body(string body) =>
        Base64Block(Convert.ToBase64String(Encoding.UTF8.GetBytes(body)));

    // fold base64 into 76-char lines like a real MIME part
    private static string Base64Block(string b64)
    {
        var sb = new StringBuilder();
        for (int i = 0; i < b64.Length; i += 76)
        {
            sb.Append(b64.AsSpan(i, Math.Min(76, b64.Length - i))).AppendLine();
        }
        return sb.ToString().TrimEnd();
    }
}
