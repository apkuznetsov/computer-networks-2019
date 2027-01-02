using System;
using System.Collections.Generic;

namespace Lab3
{
    // Pure parsing of an FTP LIST (ListDirectoryDetails) response — the exact rules
    // FtpClient applies while walking the network:
    //  * lines are split on CR/LF, empty lines dropped;
    //  * lines whose last char is '.' (directory self/parent references) are skipped;
    //  * '-' starts a file entry, 'd' starts a directory entry, other lines are ignored;
    //  * the name is the tail of the whitespace-split line, possibly spanning spaces.
    public static class FtpListParser
    {
        public readonly struct Entry
        {
            public Entry(string name, bool isDirectory)
            {
                Name = name;
                IsDirectory = isDirectory;
            }

            public string Name { get; }
            public bool IsDirectory { get; }
        }

        public static List<Entry> Parse(string stringResponse)
        {
            var entries = new List<Entry>();

            char[] separator = { '\r', '\n' };
            string[] lines = stringResponse.Split(separator, StringSplitOptions.RemoveEmptyEntries);

            foreach (string line in lines)
            {
                if (line[line.Length - 1] == '.') // ссылки на каталоги
                    continue;

                if (line[0] == '-')
                    entries.Add(new Entry(GetDirectoryName(line), false));

                if (line[0] == 'd')
                    entries.Add(new Entry(GetDirectoryName(line), true));
            }

            return entries;
        }

        public static string GetDirectoryName(string line)
        {
            /* пусть есть line:
             -rwxr-x---     1     1227     1000     193     Nov     20     2015     .bash_profile 
             */
            string[] parts = line.Split(new char[] { ' ' }, StringSplitOptions.RemoveEmptyEntries);
            /* теперь имеем parts:
             0      -rwxr-x---     
             1      1     
             2      1227     
             3      1000    
             4      193     
             5      Nov     
             6      20     
             7      2015     
             8      .bash_profile 
             */

            if (parts.Length <= 9)  // в таком случае последний элемент
                return parts[parts.Length - 1];
            else                    // если в имени есть пробелы              
            {
                var name = new System.Text.StringBuilder();

                name.Append(parts[8]);
                for (int i = 9; i < parts.Length; i++)
                    name.Append(" " + parts[i]);

                return name.ToString();
            }
        }
    }
}
